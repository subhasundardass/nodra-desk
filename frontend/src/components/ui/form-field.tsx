import type { ReactNode } from "react";

import { cn } from "../../lib/utils";

interface FormFieldProps {
  label: string;
  htmlFor?: string;
  required?: boolean;
  hint?: string;
  error?: string;
  children: ReactNode;
  className?: string;
}

export function FormField({
  label,
  htmlFor,
  required,
  hint,
  error,
  children,
  className,
}: FormFieldProps) {
  return (
    <div className={cn("grid min-w-0 gap-1", className)}>
      <label htmlFor={htmlFor} className="text-xs font-semibold text-[#303030]">
        {label}
        {required ? <span className="ml-0.5 text-[#a4262c]">*</span> : null}
      </label>
      {children}
      {error ? (
        <p className="text-[11px] text-[#a4262c]" role="alert">{error}</p>
      ) : hint ? (
        <p className="text-[11px] text-[#626262]">{hint}</p>
      ) : null}
    </div>
  );
}
