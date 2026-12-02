package integration

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
	"kony-dashboard/apps/api/db"
	"kony-dashboard/apps/api/internal/admin"
	"kony-dashboard/apps/api/internal/analytics"
	"kony-dashboard/apps/api/internal/auth"
	"kony-dashboard/apps/api/internal/imports"
	"kony-dashboard/apps/api/internal/platform/config"
	"kony-dashboard/apps/api/internal/platform/database"
	"kony-dashboard/apps/api/internal/platform/database/sqlcgen"
	"kony-dashboard/apps/api/internal/production"
	"kony-dashboard/apps/api/internal/reports"
	"kony-dashboard/apps/api/internal/storage"
)

func buildXLSX(t *testing.T, headers []string, rows [][]any) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	if err := f.SetSheetRow("Sheet1", "A1", &headers); err != nil {
		t.Fatalf("set header row: %v", err)
	}
	for i, r := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := f.SetSheetRow("Sheet1", cell, &r); err != nil {
			t.Fatalf("set row %d: %v", i+2, err)
		}
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("write xlsx: %v", err)
	}
	return buf.Bytes()
}

func TestPostgres_EndToEndSnapshotWorkflowAndAnalytics(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping live PostgreSQL integration test")
	}

	ctx := context.Background()
	pool, err := database.NewPool(ctx, config.DatabaseConfig{
		URL:            dbURL,
		MaxConns:       5,
		MinConns:       1,
		ConnectTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	defer pool.Close()

	if err := db.MigrateUp(ctx, pool); err != nil {
		t.Fatalf("migrate up: %v", err)
	}

	_, err = pool.Exec(ctx, `
		TRUNCATE TABLE
			work_center_aliases,
			production_order_history,
			production_orders,
			import_staging_rows,
			import_batches,
			audit_logs,
			user_identities,
			user_sessions,
			users
		CASCADE`)
	if err != nil {
		t.Fatalf("truncate tables: %v", err)
	}

	adminID := uuid.New()
	queries := sqlcgen.New(pool)
	adminHash, _ := auth.HashPassword("AdminSecret#2026")
	_, err = queries.CreateUser(ctx, sqlcgen.CreateUserParams{
		ID:           adminID,
		Email:        "admin@kony.local",
		DisplayName:  "Root Admin",
		PasswordHash: &adminHash,
		Role:         string(auth.RoleAdmin),
		IsActive:     true,
	})
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}

	adminSvc := admin.NewService(admin.NewPostgresRepository(pool))
	pmPass := "ManagerPass#2026"
	pmUser, err := adminSvc.CreateUser(ctx, adminID, admin.CreateUserInput{
		Email:           "pm@kony.local",
		DisplayName:     "Prod Manager",
		Role:            auth.RoleProductionManager,
		InitialPassword: &pmPass,
	})
	if err != nil {
		t.Fatalf("create pm user: %v", err)
	}

	authSvc := auth.NewService(auth.NewPostgresStore(queries), time.Hour)
	sess, err := authSvc.Login(ctx, "pm@kony.local", pmPass)
	if err != nil {
		t.Fatalf("pm login failed: %v", err)
	}
	if _, err := authSvc.ResolveSession(ctx, sess.RawToken); err != nil {
		t.Fatalf("resolve pm session failed: %v", err)
	}

	store := storage.NewMemoryStore()
	repo := imports.NewPostgresRepository(pool)
	svc := imports.NewService(repo, store, imports.DefaultMaxUploadBytes)
	worker := imports.NewWorker(repo, store, slog.Default(), time.Second)

	file1 := buildXLSX(t, imports.RequiredHeaders, [][]any{
		{"001001", "ITEM-A", "Primer Coat", 100, "Estimated", "Material consumption", "Kony", "Kony-41", "1", "2026-05-10", "KONY", "Primer Coat A"},
		{"001002", "ITEM-B", "Top Coat", 200, "Ended", "Ended", "Kony", "KONY-41", "2", "2026-05-11", "", "Top Coat B"},
	})

	batch1, err := svc.Create(ctx, imports.CreateImportInput{
		Filename:   "file1.xlsx",
		Body:       bytes.NewReader(file1),
		Size:       int64(len(file1)),
		UploadedBy: pmUser.ID,
	})
	if err != nil {
		t.Fatalf("upload file1: %v", err)
	}
	if processed, err := worker.RunOnce(ctx); err != nil || !processed {
		t.Fatalf("worker validate file1 failed: processed=%v err=%v", processed, err)
	}

	preview1, err := svc.GetPreview(ctx, batch1.ID, 1, 25)
	if err != nil || preview1.Batch.State != imports.StatusReadyForReview || preview1.Batch.NewRows != 2 {
		t.Fatalf("unexpected file1 preview: %+v err=%v", preview1.Batch, err)
	}

	if _, err := svc.RequestApply(ctx, batch1.ID, pmUser.ID, true); err != nil {
		t.Fatalf("request apply file1: %v", err)
	}
	if processed, err := worker.RunOnce(ctx); err != nil || !processed {
		t.Fatalf("worker apply file1 failed: processed=%v err=%v", processed, err)
	}

	dupBatch, err := svc.Create(ctx, imports.CreateImportInput{
		Filename:   "file2-dup.xlsx",
		Body:       bytes.NewReader(file1),
		Size:       int64(len(file1)),
		UploadedBy: pmUser.ID,
	})
	if err != nil || dupBatch.State != imports.StatusDuplicateNoop {
		t.Fatalf("expected duplicate_noop, got %+v err=%v", dupBatch, err)
	}

	file3 := buildXLSX(t, imports.RequiredHeaders, [][]any{
		{"001001", "ITEM-A", "Primer Coat", 100, "Ended", "Ended", "Kony", "Kony-41", "1", "2026-05-10", "KONY", "Primer Coat A"},
		{"001003", "ITEM-C", "Clear Coat", 350, "Created", "", "Kony", "KONY-41", "3", "2026-05-12", "RTL W/B", "Clear Coat C"},
	})

	batch3, err := svc.Create(ctx, imports.CreateImportInput{
		Filename:   "file3.xlsx",
		Body:       bytes.NewReader(file3),
		Size:       int64(len(file3)),
		UploadedBy: pmUser.ID,
	})
	if err != nil {
		t.Fatalf("upload file3: %v", err)
	}
	if _, err := worker.RunOnce(ctx); err != nil {
		t.Fatalf("worker validate file3: %v", err)
	}
	if _, err := svc.RequestApply(ctx, batch3.ID, pmUser.ID, true); err != nil {
		t.Fatalf("request apply file3: %v", err)
	}
	if _, err := worker.RunOnce(ctx); err != nil {
		t.Fatalf("worker apply file3: %v", err)
	}

	prodRepo := production.NewPostgresRepository(pool)
	ordersPage, err := prodRepo.ListProductionOrders(ctx, production.ListOrdersInput{
		Filters:       production.ProductionFilters{SnapshotScope: production.ScopeLatest},
		Page:          1,
		PageSize:      25,
		SortBy:        "productionCode",
		SortDirection: "ASC",
	})
	if err != nil || ordersPage.Meta.Pagination.TotalItems != 2 {
		t.Fatalf("expected 2 orders in latest snapshot, got %+v err=%v", ordersPage.Meta.Pagination, err)
	}

	missingOrder, err := prodRepo.GetProductionOrder(ctx, "001002")
	if err != nil || missingOrder.PresentInLatestSnapshot {
		t.Fatalf("expected 001002 present_in_latest_snapshot=false, got %+v err=%v", missingOrder, err)
	}
	hist, err := prodRepo.GetProductionOrderHistory(ctx, "001002", 1, 10)
	if err != nil || len(hist.Data) != 2 || hist.Data[0].Action != "missing_from_snapshot" {
		t.Fatalf("expected missing_from_snapshot history entry, got %+v err=%v", hist.Data, err)
	}

	analyticsRepo := analytics.NewPostgresRepository(pool)
	summary, err := analyticsRepo.GetDashboardSummary(ctx, production.ProductionFilters{SnapshotScope: production.ScopeLatest})
	if err != nil || summary.ProductionOrderCount != 2 || summary.OpenOrderCount != 1 || summary.CasefoldVariantGroups != 1 {
		t.Fatalf("unexpected dashboard summary: %+v err=%v", summary, err)
	}

	snap1Summary, err := analyticsRepo.GetDashboardSummary(ctx, production.ProductionFilters{SnapshotID: &batch1.ID})
	if err != nil || snap1Summary.ProductionOrderCount != 2 || snap1Summary.QuantitySum != "300.000" {
		t.Fatalf("unexpected File 1 snapshot summary: %+v err=%v", snap1Summary, err)
	}

	comp, err := analyticsRepo.CompareSnapshots(ctx, batch1.ID, batch3.ID, production.ProductionFilters{})
	if err != nil || comp.BaseSummary.QuantitySum != "300.000" || comp.TargetSummary.QuantitySum != "450.000" {
		t.Fatalf("unexpected snapshot comparison: %+v err=%v", comp, err)
	}

	if _, err := adminSvc.ReplaceWorkCenterAliases(ctx, adminID, []admin.AliasMappingInput{
		{RawLabel: "Kony-41", CanonicalKey: "KONY-41"},
	}); err != nil {
		t.Fatalf("replace aliases failed: %v", err)
	}
	mergedSummary, err := analyticsRepo.GetDashboardSummary(ctx, production.ProductionFilters{SnapshotScope: production.ScopeLatest})
	if err != nil || mergedSummary.WorkCenterCount != 1 || mergedSummary.CasefoldVariantGroups != 0 {
		t.Fatalf("expected aliases to merge work centers to 1, got %+v err=%v", mergedSummary, err)
	}

	reportSvc := reports.NewService(prodRepo, 1000)
	rc, _, err := reportSvc.BuildProductionWorkbook(ctx, production.ProductionFilters{SnapshotScope: production.ScopeLatest})
	if err != nil {
		t.Fatalf("build report workbook failed: %v", err)
	}
	_ = rc.Close()

	disable := false
	if _, err := adminSvc.UpdateUser(ctx, adminID, pmUser.ID, admin.UpdateUserInput{IsActive: &disable}); err != nil {
		t.Fatalf("disable pm failed: %v", err)
	}
	if _, err := authSvc.ResolveSession(ctx, sess.RawToken); err == nil {
		t.Fatal("expected revoked session after user deactivation")
	}

	// Real 16,377-row Data Ax Sistem.xlsx integration test
	samplePath := filepath.Join("..", "..", "..", "..", "Data Ax Sistem.xlsx")
	if rawSample, err := os.ReadFile(samplePath); err == nil {
		sampleBatch, err := svc.Create(ctx, imports.CreateImportInput{
			Filename:   "Data Ax Sistem.xlsx",
			Body:       bytes.NewReader(rawSample),
			Size:       int64(len(rawSample)),
			UploadedBy: adminID,
		})
		if err != nil {
			t.Fatalf("upload real sample: %v", err)
		}
		if _, err := worker.RunOnce(ctx); err != nil {
			t.Fatalf("validate real sample: %v", err)
		}
		if _, err := svc.RequestApply(ctx, sampleBatch.ID, adminID, true); err != nil {
			t.Fatalf("request apply real sample: %v", err)
		}
		if _, err := worker.RunOnce(ctx); err != nil {
			t.Fatalf("apply real sample: %v", err)
		}
		realSummary, err := analyticsRepo.GetDashboardSummary(ctx, production.ProductionFilters{SnapshotScope: production.ScopeLatest})
		if err != nil {
			t.Fatalf("summary after real sample: %v", err)
		}
		if realSummary.ProductionOrderCount != 16377 || realSummary.OpenOrderCount != 80 || realSummary.DistinctItemCount != 518 {
			t.Fatalf("real sample counts mismatch: %+v", realSummary)
		}
	}
}
