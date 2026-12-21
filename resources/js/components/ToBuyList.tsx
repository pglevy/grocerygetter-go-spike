import { PencilSimpleIcon, ShoppingCartIcon, TrashIcon, XIcon } from '@phosphor-icons/react';

import { clearPurchased, removeItem, togglePurchased } from '../hooks/useItemActions';
import { cn } from '../lib/utils';
import type { Item } from '../types';
import { CategoryGroups } from './CategoryGroups';
import { EmptyState } from './EmptyState';
import { NoMatches } from './NoMatches';
import { Button } from './ui/button';

export function ToBuyList({
    items,
    search,
    onAddSearch,
    onEdit,
}: {
    items: Item[];
    search: string;
    onAddSearch: (name: string) => void;
    onEdit: (item: Item) => void;
}) {
    return (
        <div id="tobuy-content" className="[&>*:not(:first-child)]:border-t-2">
            <CategoryGroups
                items={items}
                renderItem={(item) => (
                    <div className="flex items-center gap-3 py-4 pl-1.5">
                        <input
                            type="checkbox"
                            aria-label={`Purchased: ${item.name}`}
                            className="h-5 w-5 shrink-0 accent-primary"
                            checked={item.purchased}
                            disabled={item.id < 0}
                            onChange={() => togglePurchased(item)}
                        />
                        <div className={cn('flex min-w-0 flex-1 flex-col gap-0.5', item.purchased && 'line-through')}>
                            <p className={cn('font-medium', item.purchased && 'text-muted-foreground')}>{item.name}</p>
                            {item.note && <p className="text-sm text-muted-foreground">{item.note}</p>}
                        </div>
                        <div className="flex shrink-0 items-center gap-2">
                            <Button
                                variant="ghost"
                                size="icon"
                                disabled={item.id < 0}
                                onClick={() => onEdit(item)}
                                aria-label="Edit item"
                                className="hover:bg-accent/50"
                            >
                                <PencilSimpleIcon />
                            </Button>
                            <Button
                                variant="ghost"
                                size="icon"
                                disabled={item.id < 0}
                                onClick={() => removeItem(item)}
                                aria-label="Remove item"
                                className="hover:bg-destructive/10 hover:text-destructive"
                            >
                                <XIcon />
                            </Button>
                        </div>
                    </div>
                )}
            />

            {items.some((item) => item.purchased) && (
                <div className="mb-6">
                    <button
                        type="button"
                        className="mt-4 flex w-full items-center justify-center gap-2 rounded-md bg-destructive/10 px-4 py-3 text-destructive transition hover:bg-destructive/20"
                        onClick={clearPurchased}
                    >
                        <TrashIcon size={16} />
                        Clear Purchased Items
                    </button>
                </div>
            )}

            {items.length === 0 &&
                (search ? (
                    <NoMatches icon={ShoppingCartIcon} search={search} onAdd={onAddSearch} />
                ) : (
                    <EmptyState
                        icon={ShoppingCartIcon}
                        title="Your shopping list is empty"
                        hint="Add items with the + button, or from your favorites"
                    />
                ))}
        </div>
    );
}
