import { Form, Head, Link } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import { categoryLabels, type Category, type Item, type ListType } from '../../types';

const categories = Object.keys(categoryLabels) as Category[];

const lists: { type: ListType; title: string }[] = [
    { type: 'tobuy', title: 'Groceries' },
    { type: 'favorites', title: 'Favorites' },
];

const field = 'rounded-md border border-gray-300 bg-white px-3 py-2 text-sm outline-none focus:border-gray-900';

export default function Index({ items }: { items: Item[] }) {
    return (
        <AppLayout>
            <Head title="My lists" />

            <Form action="/items" method="post" resetOnSuccess={['name']} className="mb-8">
                {({ errors, processing }) => (
                    <>
                        <div className="flex flex-wrap gap-2">
                            <input
                                name="name"
                                placeholder="Add an item"
                                aria-label="Item name"
                                autoComplete="off"
                                className={`${field} w-full`}
                            />
                            <select name="category" aria-label="Category" className={field}>
                                {categories.map((category) => (
                                    <option key={category} value={category}>
                                        {categoryLabels[category]}
                                    </option>
                                ))}
                            </select>
                            <select name="list_type" aria-label="List" className={field}>
                                {lists.map((list) => (
                                    <option key={list.type} value={list.type}>
                                        {list.title}
                                    </option>
                                ))}
                            </select>
                            <button
                                type="submit"
                                disabled={processing}
                                className="ml-auto rounded-md bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-700 disabled:opacity-50"
                            >
                                Add
                            </button>
                        </div>
                        {Object.values(errors).map((error) => (
                            <p key={error} className="mt-1 text-sm text-red-600">
                                {error}
                            </p>
                        ))}
                    </>
                )}
            </Form>

            {lists.map((list) => (
                <ItemList key={list.type} title={list.title} items={items.filter((i) => i.list_type === list.type)} />
            ))}
        </AppLayout>
    );
}

function ItemList({ title, items }: { title: string; items: Item[] }) {
    return (
        <section className="mb-8">
            <h2 className="mb-3 font-serif text-2xl">{title}</h2>
            {items.length === 0 ? (
                <p className="text-sm text-gray-500">Nothing here yet.</p>
            ) : (
                <ul className="divide-y divide-gray-200 rounded-md border border-gray-200 bg-white">
                    {items.map((item) => (
                        <li key={item.id} className="flex items-center justify-between px-4 py-3 text-sm">
                            <span>
                                {item.name} <span className="text-gray-400">· {categoryLabels[item.category]}</span>
                                {item.note && <span className="block text-gray-500">{item.note}</span>}
                            </span>
                            <Link
                                href={`/items/${item.id}`}
                                method="delete"
                                as="button"
                                preserveScroll
                                className="text-gray-400 hover:text-red-600"
                            >
                                Remove
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
}
