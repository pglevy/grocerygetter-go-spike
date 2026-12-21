import { HeartIcon, PencilSimpleIcon, PlusIcon, XIcon } from '@phosphor-icons/react';

import { addToCart, removeFromCart, sameName } from '../hooks/useItemActions';
import type { Item } from '../types';
import { CategoryGroups } from './CategoryGroups';
import { EmptyState } from './EmptyState';
import { NoMatches } from './NoMatches';
import { Button } from './ui/button';

export function FavoritesList({
    items,
    toBuy,
    search,
    onAddSearch,
    onEdit,
}: {
    items: Item[];
    toBuy: Item[];
    search: string;
    onAddSearch: (name: string) => void;
    onEdit: (item: Item) => void;
}) {
    return (
        <div id="favorites-content" className="[&>*:not(:first-child)]:border-t-2">
            <CategoryGroups
                items={items}
                renderItem={(item) => {
                    const inCart = toBuy.some((i) => !i.purchased && sameName(i.name, item.name));

                    return (
                        <div className="flex items-center gap-3 py-4 pl-1">
                            <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                                <p className="font-medium">{item.name}</p>
                                {item.note && <p className="text-sm text-muted-foreground">{item.note}</p>}
                            </div>
                            <div className="flex shrink-0 items-center gap-2">
                                <Button
                                    variant="ghost"
                                    size="icon"
                                    onClick={() => onEdit(item)}
                                    aria-label="Edit item"
                                    className="hover:bg-accent/50"
                                >
                                    <PencilSimpleIcon />
                                </Button>
                                <Button
                                    variant="ghost"
                                    size="icon"
                                    onClick={() => (inCart ? removeFromCart(item) : addToCart(item))}
                                    aria-label={inCart ? 'Remove from cart' : 'Add to cart'}
                                    className={
                                        inCart
                                            ? 'text-destructive hover:bg-destructive/10 hover:text-destructive/80'
                                            : 'text-primary hover:bg-accent/50'
                                    }
                                >
                                    {inCart ? <XIcon /> : <PlusIcon />}
                                </Button>
                            </div>
                        </div>
                    );
                }}
            />

            {items.length === 0 &&
                (search ? (
                    <NoMatches icon={HeartIcon} search={search} onAdd={onAddSearch} />
                ) : (
                    <EmptyState
                        icon={HeartIcon}
                        title="You don't have any favorites yet"
                        hint="Add items to your favorites for quick access"
                    />
                ))}
        </div>
    );
}
