import type { InputHTMLAttributes } from "react";

import { cn } from "../../lib/utils";

export interface InputProps extends InputHTMLAttributes<HTMLInputElement> {}

export function Input({ className, type = "text", ...props }: InputProps) {
  return (
    <input
      type={type}
      className={cn(
        "flex h-[26px] w-full min-w-0 rounded-none border border-[#7f9db9] bg-[#f5f5f5] px-1.5 text-sm font-semibold text-[#0a0a0a] shadow-[inset_1px_1px_2px_rgba(0,0,0,0.15)] outline-none placeholder:text-[#737373] focus:border-[#316ac5] focus:outline focus:outline-1 focus:outline-[#316ac5] disabled:cursor-not-allowed disabled:bg-[#e5e5e5] disabled:text-[#808080]",
        className,
      )}
      {...props}
    />
  );
}
