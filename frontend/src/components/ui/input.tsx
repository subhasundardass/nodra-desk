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
        "flex h-[var(--erp-control-height)] w-full min-w-0 rounded-[1px] border border-[#9ba9b7] bg-[#ffffff] px-2 text-[length:var(--erp-control-font-size)] font-semibold text-[#202020] shadow-[inset_1px_1px_2px_rgba(0,0,0,0.10)] outline-none placeholder:font-normal placeholder:text-[#888888] focus:border-[#316ac5] focus:shadow-[inset_1px_1px_2px_rgba(0,0,0,0.08),0_0_0_1px_#316ac5] disabled:cursor-not-allowed disabled:bg-[#eeeeee] disabled:text-[#808080]",
        className,
      )}
      {...props}
    />
  );
}
