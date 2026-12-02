import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, Eye, EyeOff, Lock, ShieldCheck } from "lucide-react";
import { type FormEvent, useState } from "react";
import { Navigate, useNavigate, useSearchParams } from "react-router-dom";
import {
	fetchAuthProviders,
	fetchSetupStatus,
	getGoogleLoginUrl,
	loginWithPassword,
} from "./api";
import { CURRENT_USER_QUERY_KEY, useCurrentUser } from "./use-current-user";

const OAUTH_ERROR_MESSAGES: Record<string, string> = {
	account_not_provisioned:
		"Your Google account is not provisioned yet. Contact an administrator to create your access.",
	account_disabled:
		"Your account is currently disabled. Contact an administrator.",
	google_oauth_cancelled: "Google sign-in was cancelled.",
	google_verification_failed: "Could not verify Google sign-in response.",
	invalid_oauth_state: "Sign-in session expired. Please try again.",
	google_disabled: "Google sign-in is not enabled on this server.",
};

function GoogleLogo() {
	return (
		<svg aria-hidden="true" className="h-4 w-4 shrink-0" viewBox="0 0 24 24">
			<path
				fill="#4285F4"
				d="M23.745 12.27c0-.7-.06-1.4-.19-2.07H12v4.51h6.6c-.29 1.52-1.14 2.82-2.4 3.68v3.05h3.88c2.27-2.09 3.665-5.17 3.665-9.17Z"
			/>
			<path
				fill="#34A853"
				d="M12 24c3.24 0 5.95-1.08 7.93-2.91l-3.88-3.05c-1.08.72-2.45 1.16-4.05 1.16-3.12 0-5.77-2.11-6.72-4.96H1.29v3.14C3.26 21.3 7.31 24 12 24Z"
			/>
			<path
				fill="#FBBC05"
				d="M5.28 14.24c-.24-.72-.38-1.49-.38-2.24s.14-1.52.38-2.24V6.62H1.29C.47 8.24 0 10.06 0 12s.47 3.76 1.29 5.38l3.99-3.14Z"
			/>
			<path
				fill="#EA4335"
				d="M12 4.75c1.77 0 3.35.61 4.6 1.8l3.42-3.42C17.95 1.19 15.24 0 12 0 7.31 0 3.26 2.7 1.29 6.62l3.99 3.14c.95-2.85 3.6-4.96 6.72-4.96Z"
			/>
		</svg>
	);
}

export function LoginPage() {
	const [searchParams] = useSearchParams();
	const navigate = useNavigate();
	const queryClient = useQueryClient();
	const { user, isLoading } = useCurrentUser();

	const [identifier, setIdentifier] = useState("");
	const [password, setPassword] = useState("");
	const [showPassword, setShowPassword] = useState(false);
	const [formError, setFormError] = useState<string | null>(null);

	const providersQuery = useQuery({
		queryKey: ["auth", "providers"],
		queryFn: fetchAuthProviders,
		staleTime: 300_000,
	});

	const setupQuery = useQuery({
		queryKey: ["auth", "setup"],
		queryFn: fetchSetupStatus,
		staleTime: 30_000,
	});

	const rawRedirect = searchParams.get("redirectTo") ?? "/";
	const redirectTarget =
		rawRedirect.startsWith("/") && !rawRedirect.startsWith("//")
			? rawRedirect
			: "/";

	const oauthErrorCode = searchParams.get("error");
	const oauthErrorMessage = oauthErrorCode
		? (OAUTH_ERROR_MESSAGES[oauthErrorCode] ?? "Google sign-in failed.")
		: null;

	const loginMutation = useMutation({
		mutationFn: loginWithPassword,
		onSuccess: (authenticatedUser) => {
			queryClient.setQueryData(CURRENT_USER_QUERY_KEY, authenticatedUser);
			navigate(redirectTarget, { replace: true });
		},
		onError: (err) => {
			setFormError(
				err instanceof Error
					? err.message
					: "Unable to sign in. Please try again.",
			);
		},
	});

	if (!isLoading && user) {
		return <Navigate to={redirectTarget} replace />;
	}

	if (setupQuery.data?.webSetupEnabled) {
		return <Navigate to="/setup" replace />;
	}

	function handleSubmit(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		setFormError(null);
		if (!identifier.trim() || !password) {
			setFormError("Please enter your username or email and password.");
			return;
		}
		loginMutation.mutate({ identifier: identifier.trim(), password });
	}

	const displayedError = formError ?? oauthErrorMessage;

	return (
		<div
			data-testid="login-page"
			className="grid min-h-screen bg-[#F6F7F9] lg:grid-cols-12"
		>
			<div className="relative hidden flex-col justify-between overflow-hidden bg-[#0F172A] p-10 text-slate-200 lg:col-span-5 lg:flex">
				<svg
					aria-hidden="true"
					className="pointer-events-none absolute inset-0 h-full w-full opacity-[0.06]"
				>
					<defs>
						<pattern
							id="kony-grid"
							width="32"
							height="32"
							patternUnits="userSpaceOnUse"
						>
							<path
								d="M 32 0 L 0 0 0 32"
								fill="none"
								stroke="#FFFFFF"
								strokeWidth="1"
							/>
						</pattern>
					</defs>
					<rect width="100%" height="100%" fill="url(#kony-grid)" />
				</svg>

				<div className="relative flex items-center gap-3">
					<div className="flex h-9 w-9 items-center justify-center rounded-lg bg-blue-600 font-bold text-white">
						K
					</div>
					<div>
						<p className="text-sm font-semibold tracking-tight text-white">
							Kony Monitor
						</p>
						<p className="text-xs text-slate-400">
							AX Production Snapshot Workspace
						</p>
					</div>
				</div>

				<div className="relative space-y-6">
					<h2 className="text-2xl font-semibold leading-snug tracking-tight text-white">
						Accurate production order tracking across every AX export.
					</h2>
					<ul className="space-y-3 text-sm text-slate-300">
						<li className="flex items-start gap-2.5">
							<CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-blue-400" />
							<span>
								Immutable workbook archiving with row-level snapshot diffing.
							</span>
						</li>
						<li className="flex items-start gap-2.5">
							<ShieldCheck className="mt-0.5 h-4 w-4 shrink-0 text-emerald-400" />
							<span>
								Pre-provisioned team access with local and Google OAuth sign-in.
							</span>
						</li>
						<li className="flex items-start gap-2.5">
							<Lock className="mt-0.5 h-4 w-4 shrink-0 text-amber-400" />
							<span>
								Case-variant hygiene checks and role-scoped audit history.
							</span>
						</li>
					</ul>
				</div>

				<p className="relative text-xs text-slate-500">
					Authorized Kony Operations personnel only.
				</p>
			</div>

			<div className="flex items-center justify-center px-4 py-12 sm:px-6 lg:col-span-7">
				<div className="w-full max-w-md rounded-xl border border-slate-200/90 bg-white p-8 shadow-[0_1px_3px_rgba(15,23,42,0.06)]">
					<div className="border-b border-slate-100 pb-5">
						<p className="text-xs font-medium text-blue-700">Kony Operations</p>
						<h1 className="mt-1 text-xl font-semibold tracking-tight text-slate-900">
							Sign in to Production Monitoring
						</h1>
						<p className="mt-1 text-xs text-slate-500">
							Use your assigned company credentials or Google account.
						</p>
					</div>

					{displayedError && (
						<div
							role="alert"
							className="mt-5 rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-xs font-medium text-red-800"
						>
							{displayedError}
						</div>
					)}

					<form onSubmit={handleSubmit} className="mt-5 space-y-4">
						<div>
							<label
								htmlFor="identifier"
								className="block text-xs font-medium text-slate-700"
							>
								Username or email
							</label>
							<input
								id="identifier"
								name="identifier"
								type="text"
								autoComplete="username"
								value={identifier}
								onChange={(e) => setIdentifier(e.target.value)}
								className="mt-1.5 block w-full rounded-lg border border-slate-300 bg-white px-3.5 py-2 text-sm text-slate-900 placeholder:text-slate-400 transition focus:border-blue-600 focus:outline-none"
								placeholder="name@company.com or username"
							/>
						</div>

						<div>
							<label
								htmlFor="password"
								className="block text-xs font-medium text-slate-700"
							>
								Password
							</label>
							<div className="relative mt-1.5">
								<input
									id="password"
									name="password"
									type={showPassword ? "text" : "password"}
									autoComplete="current-password"
									value={password}
									onChange={(e) => setPassword(e.target.value)}
									className="block w-full rounded-lg border border-slate-300 bg-white px-3.5 py-2 pr-10 text-sm text-slate-900 placeholder:text-slate-400 transition focus:border-blue-600 focus:outline-none"
								/>
								<button
									type="button"
									onClick={() => setShowPassword((v) => !v)}
									aria-label={showPassword ? "Hide secret" : "Show secret"}
									title={showPassword ? "Hide password" : "Show password"}
									className="absolute inset-y-0 right-2.5 flex items-center text-slate-400 transition hover:text-slate-700"
								>
									{showPassword ? (
										<EyeOff className="h-4 w-4" />
									) : (
										<Eye className="h-4 w-4" />
									)}
								</button>
							</div>
						</div>

						<button
							type="submit"
							disabled={loginMutation.isPending}
							className="w-full rounded-lg bg-[#0F172A] px-4 py-2.5 text-sm font-medium text-white shadow-xs transition hover:bg-slate-800 active:scale-[0.995] disabled:cursor-not-allowed disabled:opacity-60"
						>
							{loginMutation.isPending ? "Signing in..." : "Sign in"}
						</button>
					</form>

					<div className="mt-5 border-t border-slate-100 pt-5">
						{providersQuery.data?.googleEnabled ? (
							<a
								href={getGoogleLoginUrl(redirectTarget)}
								className="flex w-full items-center justify-center gap-2.5 rounded-lg border border-slate-300 bg-white px-4 py-2.5 text-sm font-medium text-slate-800 transition hover:bg-slate-50"
							>
								<GoogleLogo />
								<span>Sign in with Google</span>
							</a>
						) : (
							<button
								type="button"
								onClick={() =>
									setFormError(
										"Google OAuth is not configured yet. Set GOOGLE_OAUTH_ENABLED=true and your Google OAuth credentials in deploy/.env to activate it.",
									)
								}
								className="flex w-full items-center justify-center gap-2.5 rounded-lg border border-slate-300 bg-slate-50 px-4 py-2.5 text-sm font-medium text-slate-700 transition hover:bg-slate-100"
							>
								<GoogleLogo />
								<span>Sign in with Google</span>
							</button>
						)}
						<p className="mt-2.5 text-center text-[11px] text-slate-500">
							Requires an existing pre-provisioned account.
						</p>
					</div>
				</div>
			</div>
		</div>
	);
}
