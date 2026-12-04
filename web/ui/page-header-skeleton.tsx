import type { ReactNode } from "react";
import { Skeleton } from "./skeleton";

interface PageHeaderSkeletonProps {
  titleWidth?: string;
  descriptionWidth?: string | null;
  children?: ReactNode;
}

export function PageHeaderSkeleton({ titleWidth = "w-48", descriptionWidth = "w-72", children }: PageHeaderSkeletonProps) {
  return (
    <div className="page-header">
      <div className="flex min-w-0 flex-col gap-1">
        <Skeleton className={`h-8 max-w-full ${titleWidth}`} />
        {descriptionWidth && <Skeleton className={`h-5 max-w-full ${descriptionWidth}`} />}
      </div>
      {children}
    </div>
  );
}
