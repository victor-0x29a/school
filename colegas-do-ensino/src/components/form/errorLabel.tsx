"use client";

import { Form } from "radix-ui";
import type { FieldError } from "react-hook-form";

export const ErrorLabel = ({ error }: { error: FieldError | undefined }) => {
  if (!error) return null;

  return (
    <Form.Message className="text-sm text-red-500">
      {error?.message}
    </Form.Message>
  );
};
