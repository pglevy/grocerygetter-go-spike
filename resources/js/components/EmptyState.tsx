import type { Icon } from '@phosphor-icons/react';
import type { ReactNode } from 'react';

export function EmptyState({
    icon: EmptyIcon,
    title,
    hint,
    children,
}: {
    icon: Icon;
    title: string;
    hint: string;
    children?: ReactNode;
}) {
    return (
        <div className="flex flex-col items-center justify-center py-8 text-center">
            <EmptyIcon size={48} className="mb-4 text-muted-foreground/30" />
            <p className="text-lg text-muted-foreground">{title}</p>
            <p className="mt-2 text-sm text-muted-foreground/70">{hint}</p>
            {children}
        </div>
    );
}
