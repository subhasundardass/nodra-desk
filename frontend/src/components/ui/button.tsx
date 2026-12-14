import { Slot } from "@radix-ui/react-slot";
import { cva, type VariantProps } from "class-variance-authority";
import type { ButtonHTMLAttributes } from "react";

import { cn } from "../../lib/utils";

const buttonVariants = cva(
  "inline-flex h-[var(--erp-control-height)] items-center justify-center gap-1.5 whitespace-nowrap rounded-[2px] border px-3 text-[length:var(--erp-control-font-size)] font-medium shadow-[inset_1px_1px_0_#ffffff,inset_-1px_-1px_0_#c8c8c8] transition-none focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-[#005fb8] disabled:cursor-not-allowed disabled:opacity-60",
  {
    variants: {
      variant: {
        default: "border-[#7f9db9] bg-[#e8edf3] text-[#202020] hover:bg-[#dce6f1] active:translate-y-px active:shadow-[inset_1px_1px_2px_rgba(0,0,0,0.2)]",
        secondary: "border-[#b5b5b5] bg-[#f3f3f3] text-[#202020] hover:bg-[#e9e9e9] active:bg-[#dedede]",
        outline: "border-[#9ba9b7] bg-white text-[#202020] hover:bg-[#f3f7fb] active:bg-[#e5edf5]",
        ghost: "border-transparent bg-transparent text-[#202020] shadow-none hover:border-[#d1d1d1] hover:bg-[#ededed]",
        destructive: "border-[#a4262c] bg-[#c42b32] text-white shadow-[inset_1px_1px_0_#ffffff55,inset_-1px_-1px_0_#7d171c] hover:bg-[#a4262c] active:translate-y-px",
      },
      size: {
        default: "h-[var(--erp-control-height)] px-3",
        sm: "h-[var(--erp-control-height)] px-2 text-xs",
        icon: "size-[var(--erp-control-height)] p-0",
      },
    },
    defaultVariants: { variant: "default", size: "default" },
  },
);

export interface ButtonProps
  extends ButtonHTMLAttributes<HTMLButtonElement>,
    VariantProps<typeof buttonVariants> {
  asChild?: boolean;
}

export function Button({
  className,
  variant,
  size,
  asChild = false,
  ...props
}: ButtonProps) {
  const Component = asChild ? Slot : "button";
  return (
    <Component
      className={cn(buttonVariants({ variant, size }), className)}
      {...props}
    />
  );
}

export { buttonVariants };
