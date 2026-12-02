import type { HTMLAttributes } from "react";
import { cn } from "@/lib/cn";

/** Kartu kaca dasar dengan sudut membulat, blur, dan garis mint tipis. */
export function GlassCard({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return <div className={cn("glass", className)} {...props} />;
}
