import type { InputHTMLAttributes, Ref } from "react";

import { cn } from "../../lib/utils";

export interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  ref?: Ref<HTMLInputElement>;
}

export function Input({ className, type = "text", ref, ...props }: InputProps) {
  return (
    <input
      ref={ref}
      type={type}
      className={cn(
        "erp-input flex w-full min-w-0 px-2 text-[length:var(--erp-control-font-size)] font-medium placeholder:font-normal",
        className,
      )}
      {...props}
    />
  );
}
