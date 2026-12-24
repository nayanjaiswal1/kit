"use client";

import type { ComponentProps } from "react";
import type { Control, FieldPath, FieldValues } from "react-hook-form";

import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "./form";
import { Input } from "./input";
import { PasswordInput } from "./password-input";

interface FormInputFieldProps<TValues extends FieldValues>
  extends Omit<ComponentProps<typeof Input>, "name"> {
  control: Control<TValues>;
  name: FieldPath<TValues>;
  label: string;
  hideLabel?: boolean;
  description?: string;
  serverError?: string;
}

export function FormInputField<TValues extends FieldValues>({
  control,
  name,
  label,
  hideLabel,
  description,
  serverError,
  type,
  required,
  ...inputProps
}: FormInputFieldProps<TValues>) {
  return (
    <FormField
      control={control}
      name={name}
      render={({ field }) => (
        <FormItem>
          <FormLabel className={hideLabel ? "sr-only" : undefined} required={required}>{label}</FormLabel>
          <FormControl>
            {type === "password" ? (
              <PasswordInput aria-required={required || undefined} {...inputProps} {...field} />
            ) : (
              <Input aria-required={required || undefined} type={type} {...inputProps} {...field} />
            )}
          </FormControl>
          {description && <FormDescription>{description}</FormDescription>}
          <FormMessage>{serverError}</FormMessage>
        </FormItem>
      )}
    />
  );
}
