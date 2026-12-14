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
        "erp-input flex w-full min-w-0 rounded-[2px] border border-[#c5cbd2] bg-[#f7f8fa] px-2 text-[length:var(--erp-control-font-size)] font-medium text-[#202020] shadow-[inset_1px_1px_3px_rgba(0,0,0,0.12)] outline-none placeholder:font-normal placeholder:text-[#888888] focus:border-[#6b91bd] focus:bg-[#ffffff] focus:shadow-[inset_1px_1px_2px_rgba(0,0,0,0.08),0_0_0_1px_#6b91bd] disabled:cursor-not-allowed disabled:bg-[#eeeeee] disabled:text-[#808080]",
        className,
      )}
      {...props}
    />
  );
}
