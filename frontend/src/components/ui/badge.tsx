import { cva, type VariantProps } from "class-variance-authority";
import type { HTMLAttributes } from "react";

import { cn } from "../../lib/utils";

const badgeVariants = cva("erp-badge", {
  variants: {
    variant: {
      default: "",
      secondary: "erp-badge--secondary",
      outline: "erp-badge--outline",
      success: "erp-badge--success",
      warning: "erp-badge--warning",
      danger: "erp-badge--danger",
    },
  },
  defaultVariants: { variant: "default" },
});

export interface BadgeProps
  extends HTMLAttributes<HTMLSpanElement>,
    VariantProps<typeof badgeVariants> {}

export function Badge({ className, variant, ...props }: BadgeProps) {
  return <span className={cn(badgeVariants({ variant }), className)} {...props} />;
}
