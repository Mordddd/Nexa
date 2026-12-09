import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useState } from "react";
import { Hexagon } from "lucide-react";
import { post } from "../lib/api";
import { useAuth, toast } from "../lib/store";
import { Button, Card, Input, Label, FieldError } from "../components/ui";
import type { User } from "../lib/types";

const registerSchema = z.object({
  name: z.string().min(2, "Enter your full name"),
  email: z.string().email("Enter a valid email address"),
  password: z.string().min(8, "Password must be at least 8 characters").regex(/[A-Za-z]/, "Password must contain a letter").regex(/[0-9]/, "Password must contain a number"),
  password_confirmation: z.string(),
}).refine((d) => d.password === d.password_confirmation, { message: "Passwords do not match", path: ["password_confirmation"] });
const loginSchema = z.object({ email: z.string().email("Enter a valid email address"), password: z.string().min(1, "Enter your password") });
const emailSchema = z.object({ email: z.string().email("Enter a valid email address") });
const resetSchema = z.object({ password: z.string().min(8, "Password must be at least 8 characters"), password_confirmation: z.string() })
  .refine((d) => d.password === d.password_confirmation, { message: "Passwords do not match", path: ["password_confirmation"] });

function Shell({ title, body, children }: { title: string; body: string; children: React.ReactNode }) {
  return (
    <div className="flex min-h-screen items-center justify-center bg-bg px-4 py-12">
      <div className="w-full max-w-md">
        <Link to="/" className="mb-8 flex items-center justify-center gap-2 text-lg font-medium"><Hexagon size={22} strokeWidth={1.5} className="text-accent" />Nexora</Link>
        <Card className="p-8">
          <h1 className="text-xl font-medium">{title}</h1>
          <p className="mt-1.5 text-sm text-muted">{body}</p>
          <div className="mt-8">{children}</div>
        </Card>
      </div>
    </div>
  );
}

export function RegisterPage() {
  const navigate = useNavigate();
  const { setAuth } = useAuth();
  const [serverError, setServerError] = useState("");
  const { register, handleSubmit, formState: { errors, isSubmitting } } = useForm<z.infer<typeof registerSchema>>({ resolver: zodResolver(registerSchema) });
  async function onSubmit(v: z.infer<typeof registerSchema>) {
    setServerError("");
    try {
      const res = await post<{ user: User; access_token?: string; token?: string }>("/auth/register", { name: v.name, email: v.email, password: v.password, password_confirmation: v.password_confirmation });
      setAuth(res.user, res.access_token || res.token || null);
      toast.success("Account created", "Check your email to verify your account.");
      navigate("/app");
    } catch (e) { setServerError(e instanceof Error ? e.message : "Registration failed"); }
  }
  return (
    <Shell title="Create your account" body="A wallet is created for you on registration.">
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
        <div><Label htmlFor="name">Full name</Label><Input id="name" autoComplete="name" {...register("name")} /><FieldError msg={errors.name?.message} /></div>
        <div><Label htmlFor="email">Email</Label><Input id="email" type="email" autoComplete="email" {...register("email")} /><FieldError msg={errors.email?.message} /></div>
        <div><Label htmlFor="password">Password</Label><Input id="password" type="password" autoComplete="new-password" {...register("password")} /><FieldError msg={errors.password?.message} /></div>
        <div><Label htmlFor="password_confirmation">Confirm password</Label><Input id="password_confirmation" type="password" autoComplete="new-password" {...register("password_confirmation")} /><FieldError msg={errors.password_confirmation?.message} /></div>
        {serverError && <p className="text-sm text-error">{serverError}</p>}
        <Button type="submit" className="w-full" disabled={isSubmitting}>{isSubmitting ? "Creating account…" : "Create account"}</Button>
      </form>
      <p className="mt-6 text-center text-sm text-muted">Already have an account? <Link to="/login" className="text-ink underline underline-offset-4">Log in</Link></p>
    </Shell>
  );
}

export function LoginPage() {
  const navigate = useNavigate();
  const { setAuth } = useAuth();
  const [serverError, setServerError] = useState("");
  const { register, handleSubmit, formState: { errors, isSubmitting } } = useForm<z.infer<typeof loginSchema>>({ resolver: zodResolver(loginSchema) });
  async function onSubmit(v: z.infer<typeof loginSchema>) {
    setServerError("");
    try {
      const res = await post<{ user: User; access_token?: string; token?: string }>("/auth/login", v);
      setAuth(res.user, res.access_token || res.token || null);
      toast.success("Logged in");
      navigate("/app");
    } catch (e) { setServerError(e instanceof Error ? e.message : "Login failed"); }
  }
  return (
    <Shell title="Log in to Nexora" body="Use the email and password you registered with.">
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
        <div><Label htmlFor="email">Email</Label><Input id="email" type="email" autoComplete="email" {...register("email")} /><FieldError msg={errors.email?.message} /></div>
        <div><Label htmlFor="password">Password</Label><Input id="password" type="password" autoComplete="current-password" {...register("password")} /><FieldError msg={errors.password?.message} /></div>
        {serverError && <p className="text-sm text-error">{serverError}</p>}
        <Button type="submit" className="w-full" disabled={isSubmitting}>{isSubmitting ? "Logging in…" : "Log in"}</Button>
      </form>
      <div className="mt-6 flex items-center justify-between text-sm">
        <Link to="/forgot-password" className="text-muted hover:text-ink">Forgot password?</Link>
        <Link to="/register" className="text-muted hover:text-ink">Create an account</Link>
      </div>
    </Shell>
  );
}

export function ForgotPage() {
  const [done, setDone] = useState(false);
  const [serverError, setServerError] = useState("");
  const { register, handleSubmit, formState: { errors, isSubmitting } } = useForm<z.infer<typeof emailSchema>>({ resolver: zodResolver(emailSchema) });
  async function onSubmit(v: z.infer<typeof emailSchema>) {
    setServerError("");
    try { await post("/auth/forgot-password", v); setDone(true); }
    catch (e) { setServerError(e instanceof Error ? e.message : "Request failed"); }
  }
  return (
    <Shell title="Reset your password" body="We will send a reset link if an account exists for that email.">
      {done ? (
        <div><p className="text-sm leading-6 text-muted">If an account exists for that email, a reset link has been sent. If no email provider is configured, check the server console mailer in development.</p><Link to="/login" className="mt-6 inline-block"><Button variant="secondary">Back to log in</Button></Link></div>
      ) : (
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
          <div><Label htmlFor="email">Email</Label><Input id="email" type="email" autoComplete="email" {...register("email")} /><FieldError msg={errors.email?.message} /></div>
          {serverError && <p className="text-sm text-error">{serverError}</p>}
          <Button type="submit" className="w-full" disabled={isSubmitting}>{isSubmitting ? "Sending…" : "Send reset link"}</Button>
        </form>
      )}
    </Shell>
  );
}

export function ResetPage() {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const [serverError, setServerError] = useState("");
  const { register, handleSubmit, formState: { errors, isSubmitting } } = useForm<z.infer<typeof resetSchema>>({ resolver: zodResolver(resetSchema) });
  async function onSubmit(v: z.infer<typeof resetSchema>) {
    setServerError("");
    try { await post("/auth/reset-password", { token: params.get("token") || "", password: v.password, password_confirmation: v.password_confirmation }); toast.success("Password reset", "Log in with your new password."); navigate("/login"); }
    catch (e) { setServerError(e instanceof Error ? e.message : "Reset failed"); }
  }
  return (
    <Shell title="Choose a new password" body="Your reset token expires after a short time.">
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
        <div><Label htmlFor="password">New password</Label><Input id="password" type="password" autoComplete="new-password" {...register("password")} /><FieldError msg={errors.password?.message} /></div>
        <div><Label htmlFor="password_confirmation">Confirm new password</Label><Input id="password_confirmation" type="password" autoComplete="new-password" {...register("password_confirmation")} /><FieldError msg={errors.password_confirmation?.message} /></div>
        {serverError && <p className="text-sm text-error">{serverError}</p>}
        <Button type="submit" className="w-full" disabled={isSubmitting}>{isSubmitting ? "Resetting…" : "Reset password"}</Button>
      </form>
    </Shell>
  );
}
