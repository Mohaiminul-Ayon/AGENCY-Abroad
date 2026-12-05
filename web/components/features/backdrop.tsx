/** Static ambient glow + faint grid. Decorative only: no animation, no layout cost. */
export function Backdrop() {
  return (
    <div aria-hidden className="pointer-events-none absolute inset-0 -z-10 overflow-hidden">
      <div className="absolute -top-40 left-1/2 h-[28rem] w-[44rem] -translate-x-1/2 rounded-full bg-primary/20 blur-[120px] dark:bg-primary/25" />
      <div className="absolute -bottom-48 right-[-10rem] h-[24rem] w-[30rem] rounded-full bg-highlight/10 blur-[120px]" />
      <div className="absolute inset-0 bg-[linear-gradient(to_right,var(--border)_1px,transparent_1px),linear-gradient(to_bottom,var(--border)_1px,transparent_1px)] bg-[size:48px_48px] opacity-40 [mask-image:radial-gradient(ellipse_at_center,black_20%,transparent_70%)]" />
    </div>
  );
}
