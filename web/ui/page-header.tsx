interface PageHeaderProps {
  title: React.ReactNode;
  description?: React.ReactNode;
  icon?: React.ReactNode;
  badge?: React.ReactNode;
  meta?: React.ReactNode;
  alignStart?: boolean;
  children?: React.ReactNode;
}

export function PageHeader({ title, description, icon, badge, meta, alignStart, children }: PageHeaderProps) {
  const subtitle =
    typeof description === "string" ? <p className="page-description">{description}</p> : description;
  const heading = <h1 className="page-title">{title}</h1>;
  return (
    <div className={alignStart ? "page-header items-start" : "page-header"}>
      {description || icon || badge || meta ? (
        <div className="flex min-w-0 flex-col gap-1">
          {icon || badge ? (
            <div className="flex flex-wrap items-center gap-2">
              {icon}
              {heading}
              {badge}
            </div>
          ) : (
            heading
          )}
          {subtitle}
          {meta}
        </div>
      ) : (
        heading
      )}
      {children}
    </div>
  );
}
