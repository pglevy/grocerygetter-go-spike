import { XIcon } from '@phosphor-icons/react';
import * as DialogPrimitive from '@radix-ui/react-dialog';
import { useEffect, type ComponentProps, type CSSProperties } from 'react';

import { useVisibleArea } from '../../hooks/useVisibleArea';
import { cn } from '../../lib/utils';

export const Dialog = DialogPrimitive.Root;

/**
 * Fills the screen above the keyboard on phones, a centered card on wider screens.
 * Children are a column: give the part that should scroll `flex-1 overflow-y-auto`.
 */
export function DialogContent({ className, children, ...props }: ComponentProps<typeof DialogPrimitive.Content>) {
    return (
        <DialogPrimitive.Portal>
            <DialogPrimitive.Overlay className="fixed inset-0 z-50 bg-background sm:bg-black/80" />
            <Panel className={className} {...props}>
                {children}
                <DialogPrimitive.Close className="absolute right-4 top-4 rounded-sm opacity-70 hover:opacity-100 focus:outline-none focus:ring-2 focus:ring-ring">
                    <XIcon className="h-4 w-4" />
                    <span className="sr-only">Close</span>
                </DialogPrimitive.Close>
            </Panel>
        </DialogPrimitive.Portal>
    );
}

/** Separate so it only watches the screen while the dialog is open. */
function Panel({ className, ...props }: ComponentProps<typeof DialogPrimitive.Content>) {
    const area = useVisibleArea();
    const height = area?.height;

    // When the keyboard opens, keep the field being typed in on screen.
    useEffect(() => {
        document.activeElement?.scrollIntoView({ block: 'nearest' });
    }, [height]);

    const style: CSSProperties & Record<`--${string}`, string> = area
        ? { '--visible-top': `${area.top}px`, '--visible-height': `${area.height}px` }
        : {};

    return (
        <DialogPrimitive.Content
            aria-describedby={undefined}
            style={style}
            className={cn(
                'fixed left-0 top-[var(--visible-top,0px)] z-50 flex h-[var(--visible-height,100%)] w-full flex-col bg-background sm:left-1/2 sm:top-1/2 sm:h-auto sm:max-h-[90vh] sm:max-w-[425px] sm:-translate-x-1/2 sm:-translate-y-1/2 sm:rounded-lg sm:border sm:shadow-lg',
                className,
            )}
            {...props}
        />
    );
}

export function DialogTitle({ className, ...props }: ComponentProps<typeof DialogPrimitive.Title>) {
    return <DialogPrimitive.Title className={cn('text-lg font-semibold leading-none', className)} {...props} />;
}
