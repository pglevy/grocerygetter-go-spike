import { PlusIcon, type Icon } from '@phosphor-icons/react';

import { EmptyState } from './EmptyState';
import { Button } from './ui/button';

/** Offers to add what was searched for, so it needn't be typed again. */
export function NoMatches({ icon, search, onAdd }: { icon: Icon; search: string; onAdd: (name: string) => void }) {
    // Capitalize plain words; leave ones like "iPhone" or "M&Ms" as typed.
    const name = search
        .trim()
        .split(/\s+/)
        .map((word) => (word === word.toLowerCase() ? word.charAt(0).toUpperCase() + word.slice(1) : word))
        .join(' ');

    return (
        <EmptyState icon={icon} title="No matches" hint="It isn't on this list yet">
            <Button className="mt-4 h-auto min-h-10 max-w-full whitespace-normal" onClick={() => onAdd(name)}>
                <PlusIcon />
                Add “{name}”
            </Button>
        </EmptyState>
    );
}
