import { Head } from '@inertiajs/react';
import { HeartIcon, ShoppingCartIcon } from '@phosphor-icons/react';
import * as Tabs from '@radix-ui/react-tabs';
import { useLayoutEffect, useRef, useState } from 'react';

import { AppHeader } from '../../components/AppHeader';
import { FavoritesList } from '../../components/FavoritesList';
import { ItemModal, type Draft } from '../../components/ItemModal';
import { SaveFailedNotice } from '../../components/SaveFailedNotice';
import { ToBuyList } from '../../components/ToBuyList';
import type { Item, ListType } from '../../types';

const tabs = [
    { value: 'tobuy', label: 'Groceries', Icon: ShoppingCartIcon },
    { value: 'favorites', label: 'Favorites', Icon: HeartIcon },
] as const;

export default function Index({ items }: { items: Item[] }) {
    const [tab, setTab] = useState<ListType>('tobuy');
    const [search, setSearch] = useState('');
    const [editing, setEditing] = useState<Item | Draft | null>(null);

    // Each tab keeps its own place, so scrolling one list never moves the other.
    const scrolled = useRef<Record<ListType, number>>({ tobuy: 0, favorites: 0 });
    useLayoutEffect(() => {
        // The tab's rows render just after this, so wait until they're there, but still before painting.
        const frame = requestAnimationFrame(() => window.scrollTo(0, scrolled.current[tab]));

        return () => cancelAnimationFrame(frame);
    }, [tab]);

    function switchTab(value: string) {
        scrolled.current[tab] = window.scrollY;
        setTab(value === 'favorites' ? 'favorites' : 'tobuy');
    }

    const term = search.trim();
    const matching = items.filter((item) => item.name.toLowerCase().includes(term.toLowerCase()));
    const toBuy = items.filter((item) => item.list_type === 'tobuy');

    return (
        // At least a screen tall, so a short list scrolls like a long one. Otherwise Firefox on Android
        // treats the two tabs differently and the list shifts when switching.
        <Tabs.Root value={tab} onValueChange={switchTab} className="min-h-screen">
            <Head title="Grocery Getter" />
            <AppHeader search={search} onSearch={setSearch} onAdd={() => setEditing({ name: '' })} />

            <main className="mx-auto max-w-2xl px-4 pb-24 pt-[140px]">
                <Tabs.Content value="tobuy">
                    <ToBuyList
                        items={matching.filter((item) => item.list_type === 'tobuy')}
                        search={term}
                        onAddSearch={(name) => setEditing({ name })}
                        onEdit={setEditing}
                    />
                </Tabs.Content>
                <Tabs.Content value="favorites">
                    <FavoritesList
                        items={matching.filter((item) => item.list_type === 'favorites')}
                        toBuy={toBuy}
                        search={term}
                        onAddSearch={(name) => setEditing({ name })}
                        onEdit={setEditing}
                    />
                </Tabs.Content>
            </main>

            <div className="fixed bottom-0 left-0 right-0 z-40 border-t bg-background">
                <Tabs.List className="mx-auto grid h-16 w-full max-w-2xl grid-cols-2">
                    {tabs.map(({ value, label, Icon }) => (
                        <Tabs.Trigger
                            key={value}
                            value={value}
                            className="flex h-full flex-col items-center justify-center gap-1 border-t-4 border-transparent text-sm font-medium text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring data-[state=active]:border-accent data-[state=active]:text-accent-foreground"
                        >
                            <Icon size={20} />
                            <span className="text-xs">{label}</span>
                        </Tabs.Trigger>
                    ))}
                </Tabs.List>
            </div>

            <ItemModal
                editing={editing}
                defaultList={tab}
                onClose={() => setEditing(null)}
                onSaved={() => {
                    // Added from a search: show the whole list again.
                    if (editing && !('id' in editing) && editing.name) {
                        setSearch('');
                    }
                    setEditing(null);
                }}
            />
            <SaveFailedNotice />
        </Tabs.Root>
    );
}
