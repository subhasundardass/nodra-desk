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
    <div className={cn("erp-form-field", className)}>
      <label htmlFor={htmlFor} className="erp-form-field-label">
        {label}
        {required ? <span className="erp-form-field-required">*</span> : null}
      </label>
      {children}
      {error ? (
        <p className="erp-form-field-message erp-form-field-message--error" role="alert">{error}</p>
      ) : hint ? (
        <p className="erp-form-field-message">{hint}</p>
      ) : null}
    </div>
  );
}
