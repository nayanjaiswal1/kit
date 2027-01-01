"use client";

import type { Control, FieldPath, FieldValues } from "react-hook-form";

import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "./form";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "./select";

interface FormSelectFieldProps<TValues extends FieldValues> {
  control: Control<TValues>;
  name: FieldPath<TValues>;
  label: string;
  options: readonly { label: string; value: string }[];
  placeholder?: string;
  description?: string;
  serverError?: string;
  disabled?: boolean;
  required?: boolean;
}

export function FormSelectField<TValues extends FieldValues>({
  control,
  name,
  label,
  options,
  placeholder,
  description,
  serverError,
  disabled,
  required,
}: FormSelectFieldProps<TValues>) {
  return (
    <FormField
      control={control}
      name={name}
      render={({ field }) => (
        <FormItem>
          <FormLabel required={required}>{label}</FormLabel>
          <Select disabled={disabled} value={field.value} onValueChange={field.onChange}>
            <FormControl>
              <SelectTrigger aria-label={label} aria-required={required || undefined}>
                <SelectValue placeholder={placeholder}>{options.find((opt) => opt.value === field.value)?.label}</SelectValue>
              </SelectTrigger>
            </FormControl>
            <SelectContent>
              {options.map((opt) => (
                <SelectItem key={opt.value} value={opt.value}>
                  {opt.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          {description && <FormDescription>{description}</FormDescription>}
          <FormMessage>{serverError}</FormMessage>
        </FormItem>
      )}
    />
  );
}
