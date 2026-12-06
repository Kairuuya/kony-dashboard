-- +goose Up
CREATE TABLE repacking_removed_orders (
    raw_ax_id BIGINT PRIMARY KEY REFERENCES raw_ax(id) ON DELETE CASCADE,
    removed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    removed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE repacking_removed_orders;
