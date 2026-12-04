"use client";

import { Layers, type LucideIcon } from "lucide-react";
import { Checkbox } from "./checkbox";
import { cn } from "../lib/utils";

export interface ChecklistOption {
  id: string;
  label: string;
  sublabel?: string;
  group?: string;
}

interface ChecklistGridProps {
  options: ChecklistOption[];
  selected: Set<string>;
  onChange: (next: Set<string>) => void;
  disabled?: boolean;
  groupIcon?: (group: string) => LucideIcon;
}

function toggleOne(selected: Set<string>, id: string): Set<string> {
  const next = new Set(selected);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  return next;
}

function toggleMany(selected: Set<string>, ids: string[]): Set<string> {
  const next = new Set(selected);
  const allSelected = ids.every((id) => next.has(id));
  ids.forEach((id) => (allSelected ? next.delete(id) : next.add(id)));
  return next;
}

function OptionList({
  options,
  selected,
  onToggle,
  disabled,
}: {
  options: ChecklistOption[];
  selected: Set<string>;
  onToggle: (id: string) => void;
  disabled?: boolean;
}) {
  return (
    <div className="flex flex-col divide-y divide-border">
      {options.map((opt) => {
        const checked = selected.has(opt.id);
        return (
          <label
            aria-label={opt.sublabel ? `${opt.label} (${opt.sublabel})` : opt.label}
            className={cn(
              "relative block w-full min-w-0 px-6 py-3 pr-12 transition-colors focus-within:ring-2 focus-within:ring-ring focus-within:ring-offset-2 focus-within:ring-offset-background",
              disabled ? "cursor-default" : "cursor-pointer hover:bg-muted/50",
              checked && "bg-primary/5",
            )}
            htmlFor={`checklist-${opt.id}`}
            key={opt.id}
          >
            <Checkbox
              checked={checked}
              className="absolute right-6 top-3 flex h-5 w-5 items-center justify-center rounded-full border-2 bg-background transition-colors duration-fast ease-smooth"
              disabled={disabled}
              id={`checklist-${opt.id}`}
              onCheckedChange={() => onToggle(opt.id)}
            />
            <p className="font-medium text-sm truncate">{opt.label}</p>
            {opt.sublabel && <span className="text-xs text-muted-foreground">{opt.sublabel}</span>}
          </label>
        );
      })}
    </div>
  );
}

export function ChecklistGrid({ options, selected, onChange, disabled, groupIcon = () => Layers }: ChecklistGridProps) {
  const isGrouped = options.some((o) => o.group !== undefined);

  if (!isGrouped) {
    return (
      <div className="card-base p-0 rounded-sm">
        <OptionList
          disabled={disabled}
          options={options}
          selected={selected}
          onToggle={(id) => onChange(toggleOne(selected, id))}
        />
      </div>
    );
  }

  const grouped = options.reduce<Record<string, ChecklistOption[]>>((acc, opt) => {
    const key = opt.group ?? "";
    (acc[key] ??= []).push(opt);
    return acc;
  }, {});
  const groups = Object.keys(grouped).sort();

  return (
    <div className="grid-auto">
      {groups.map((group) => {
        const groupOptions = grouped[group];
        const ids = groupOptions.map((o) => o.id);
        const selectedCount = ids.filter((id) => selected.has(id)).length;
        const allSelected = selectedCount === ids.length;
        const someSelected = selectedCount > 0 && !allSelected;
        const GroupIcon = groupIcon(group);
        return (
          <section className="mb-6 break-inside-avoid" key={group}>
            <h2 className="flex items-center gap-2 text-base font-semibold tracking-tight capitalize mb-3">
              <GroupIcon aria-hidden className="h-4 w-4 text-muted-foreground" />
              {group}
            </h2>
            <div className="card-base p-0 rounded-sm">
              <div className="flex-between gap-4 p-6 pb-4">
                <span className="text-sm text-muted-foreground">
                  {selectedCount}/{ids.length} selected
                </span>
                <div className="flex items-center gap-3">
                  <span className="text-sm font-medium">Select all</span>
                  <Checkbox
                    aria-label={`Select all ${group}`}
                    checked={allSelected ? true : someSelected ? "indeterminate" : false}
                    disabled={disabled}
                    onCheckedChange={() => onChange(toggleMany(selected, ids))}
                  />
                </div>
              </div>
              <OptionList
                disabled={disabled}
                options={groupOptions}
                selected={selected}
                onToggle={(id) => onChange(toggleOne(selected, id))}
              />
            </div>
          </section>
        );
      })}
    </div>
  );
}
