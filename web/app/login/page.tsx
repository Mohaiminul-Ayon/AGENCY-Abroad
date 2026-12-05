import { Backdrop } from "@/components/features/backdrop";
import { LoginForm } from "./login-form";

export default function LoginPage() {
  return (
    <main className="relative isolate grid min-h-dvh place-items-center px-4 py-12">
      <Backdrop />
      <LoginForm />
    </main>
  );
}
