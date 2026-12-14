import { cva, type VariantProps } from "class-variance-authority";
import type { HTMLAttributes } from "react";

import { cn } from "../../lib/utils";

const badgeVariants = cva(
  "inline-flex h-5 items-center rounded-[2px] border px-1.5 text-[11px] font-semibold leading-none",
  {
    variants: {
      variant: {
        default: "border-[#c5dff5] bg-[#eff6fc] text-[#005a9e]",
        secondary: "border-[#d6d6d6] bg-[#f3f3f3] text-[#424242]",
        outline: "border-[#b5b5b5] bg-white text-[#202020]",
        success: "border-[#c8dfce] bg-[#eff7f0] text-[#256b35]",
        warning: "border-[#ead9ae] bg-[#fff8e6] text-[#805b00]",
        danger: "border-[#f1c6c7] bg-[#fdf3f4] text-[#a4262c]",
      },
    },
    defaultVariants: { variant: "default" },
  },
);

export interface BadgeProps
  extends HTMLAttributes<HTMLSpanElement>,
    VariantProps<typeof badgeVariants> {}

export function Badge({ className, variant, ...props }: BadgeProps) {
  return <span className={cn(badgeVariants({ variant }), className)} {...props} />;
}
