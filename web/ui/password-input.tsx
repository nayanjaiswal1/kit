"use client";

import * as React from "react";
import { Eye, EyeOff } from "lucide-react";
import { Input } from "./input";
import { Button } from "./button";
import { cn } from "../lib/utils";

const PasswordLabels = React.createContext({ show: "Show password", hide: "Hide password" });

function PasswordInput({
  className,
  ref,
  ...props
}: React.ComponentProps<"input">) {
  const [visible, setVisible] = React.useState(false);
  const labels = React.useContext(PasswordLabels);

  return (
    <div className="relative">
      <Input
        className={cn("pr-11", className)}
        ref={ref}
        type={visible ? "text" : "password"}
        {...props}
      />
      <Button
        aria-label={visible ? labels.hide : labels.show}
        aria-pressed={visible}
        className="absolute right-1 top-1/2 h-9 w-9 -translate-y-1/2 text-muted-foreground hover:text-foreground"
        size="icon"
        tabIndex={-1}
        type="button"
        variant="ghost"
        onClick={() => setVisible((current) => !current)}
      >
        {visible ? <EyeOff aria-hidden /> : <Eye aria-hidden />}
      </Button>
    </div>
  );
}

export { PasswordInput, PasswordLabels };
