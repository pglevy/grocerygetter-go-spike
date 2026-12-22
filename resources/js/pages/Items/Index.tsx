import { Head } from '@inertiajs/react';
import { HeartIcon, ShoppingCartIcon } from '@phosphor-icons/react';
import * as Tabs from '@radix-ui/react-tabs';
import { useState } from 'react';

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

// Each list scrolls on its own, so it keeps its place and can't move the other one. Both stay in the
// page, stacked, and the inactive one is only made invisible: that way nothing about it changes.
const panel = 'absolute inset-0 overflow-y-auto data-[state=inactive]:invisible';
const column = 'mx-auto max-w-2xl px-4 pb-8 pt-3';

export default function Index({ items }: { items: Item[] }) {
    const [tab, setTab] = useState<ListType>('tobuy');
    const [search, setSearch] = useState('');
    const [editing, setEditing] = useState<Item | Draft | null>(null);

    const term = search.trim();
    const matching = items.filter((item) => item.name.toLowerCase().includes(term.toLowerCase()));
    const toBuy = items.filter((item) => item.list_type === 'tobuy');

    return (
        <Tabs.Root
            value={tab}
            onValueChange={(value) => setTab(value === 'favorites' ? 'favorites' : 'tobuy')}
            className="flex h-dvh flex-col"
        >
            <Head title="Grocery Getter" />
            <AppHeader search={search} onSearch={setSearch} onAdd={() => setEditing({ name: '' })} />

            <main className="relative min-h-0 flex-1">
                <Tabs.Content value="tobuy" forceMount className={panel}>
                    <div className={column}>
                        <ToBuyList
                            items={matching.filter((item) => item.list_type === 'tobuy')}
                            search={term}
                            onAddSearch={(name) => setEditing({ name })}
                            onEdit={setEditing}
                        />
                    </div>
                </Tabs.Content>
                <Tabs.Content value="favorites" forceMount className={panel}>
                    <div className={column}>
                        <FavoritesList
                            items={matching.filter((item) => item.list_type === 'favorites')}
                            toBuy={toBuy}
                            search={term}
                            onAddSearch={(name) => setEditing({ name })}
                            onEdit={setEditing}
                        />
                    </div>
                </Tabs.Content>
            </main>

            <div className="border-t bg-background">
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
