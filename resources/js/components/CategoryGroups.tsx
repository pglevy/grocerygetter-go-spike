import { usePage } from '@inertiajs/react';
import { CaretDownIcon, CaretUpIcon } from '@phosphor-icons/react';
import { Fragment, useState, type ReactNode } from 'react';

import { categories } from '../lib/categories';
import type { Category, Item } from '../types';

/** Items under collapsible category headings: categories in store order, items alphabetically. */
export function CategoryGroups({ items, renderItem }: { items: Item[]; renderItem: (item: Item) => ReactNode }) {
    const [collapsed, setCollapsed] = useState<Category[]>([]);
    const { categoryOrder } = usePage<{ categoryOrder: Category[] }>().props;

    const byName = items.toSorted((a, b) => a.name.localeCompare(b.name, undefined, { sensitivity: 'base' }));
    const groups = categoryOrder
        .map((category) => ({ category, categoryItems: byName.filter((item) => item.category === category) }))
        .filter((group) => group.categoryItems.length > 0);

    return groups.map(({ category, categoryItems }) => {
        const { label, Icon, badge } = categories[category];
        const isCollapsed = collapsed.includes(category);

        return (
            <section className="pt-4" key={category}>
                <div className="mb-4 flex items-center justify-between">
                    <h2 className="flex items-center text-lg font-semibold">
                        <span className={`mr-2 inline-flex h-8 w-8 items-center justify-center rounded-full ${badge}`}>
                            <Icon size={20} />
                        </span>
                        {label}
                    </h2>
                    <button
                        type="button"
                        aria-label={`${isCollapsed ? 'Expand' : 'Collapse'} ${label}`}
                        aria-expanded={!isCollapsed}
                        className="flex h-10 w-10 items-center justify-center text-muted-foreground hover:text-foreground"
                        onClick={() =>
                            setCollapsed(
                                isCollapsed ? collapsed.filter((c) => c !== category) : [...collapsed, category],
                            )
                        }
                    >
                        {isCollapsed ? <CaretDownIcon size={20} /> : <CaretUpIcon size={20} />}
                    </button>
                </div>

                {!isCollapsed &&
                    categoryItems.map((item, index) => (
                        <Fragment key={item.id}>
                            {index > 0 && <div className="h-px bg-border" />}
                            {renderItem(item)}
                        </Fragment>
                    ))}
            </section>
        );
    });
}
