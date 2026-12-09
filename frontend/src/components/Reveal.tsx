import { useReveal } from "../lib/hooks";
import { cn } from "../lib/cn";
export function Reveal({ children, className, delay = 0 }: { children: React.ReactNode; className?: string; delay?: number }) {
  const ref = useReveal<HTMLDivElement>();
  return (
    <div ref={ref} style={{ transitionDelay: `${delay}ms` }} className={cn("reveal opacity-0 transition-[opacity,transform] duration-500 ease-[cubic-bezier(0.22,1,0.36,1)] [&.is-visible]:translate-y-0 [&.is-visible]:opacity-100 translate-y-3", className)}>
      {children}
    </div>
  );
}
