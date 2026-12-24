import type { CSSProperties, ReactNode } from "react";

import { cn } from "../../lib/utils";

export interface InlineFormFieldProps {
  label: string;
  htmlFor?: string;
  required?: boolean;
  hint?: string;
  error?: string;
  children: ReactNode;
  className?: string;
  labelWidth?: string | number;
}

export function InlineFormField({
  label,
  htmlFor,
  required = false,
  hint,
  error,
  children,
  className,
  labelWidth = "128px",
}: InlineFormFieldProps) {
  const style = {
    "--inline-form-label-width":
      typeof labelWidth === "number" ? `${labelWidth}px` : labelWidth,
  } as CSSProperties;

  return (
    <div className={cn("erp-inline-form-field", required && "erp-inline-form-field-required", error && "erp-inline-form-field-invalid", className)} style={style}>
      <label className="erp-inline-form-label" htmlFor={htmlFor}>
        {label}
        {required ? <span className="erp-inline-form-required">*</span> : null}
      </label>
      <div className="erp-inline-form-control">{children}</div>
      {error ? (
        <p className="erp-inline-form-message erp-inline-form-error" role="alert">
          {error}
        </p>
      ) : hint ? (
        <p className="erp-inline-form-message">{hint}</p>
      ) : null}
    </div>
  );
}
