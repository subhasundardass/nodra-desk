import { Slot } from "@radix-ui/react-slot";
import { cva, type VariantProps } from "class-variance-authority";
import type { ButtonHTMLAttributes } from "react";

import { cn } from "../../lib/utils";

const buttonVariants = cva("erp-button", {
  variants: {
    variant: {
      default: "",
      primary: "erp-button--primary",
      secondary: "erp-button--secondary",
      outline: "erp-button--outline",
      ghost: "erp-button--ghost",
      destructive: "erp-button--destructive",
    },
    size: {
      default: "",
      sm: "erp-button--sm",
      icon: "erp-button--icon",
    },
  },
  defaultVariants: { variant: "default", size: "default" },
});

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
