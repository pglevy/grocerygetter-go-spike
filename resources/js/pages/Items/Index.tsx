import { Form, Head, Link } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import type { Item } from '../../types';

export default function Index({ items }: { items: Item[] }) {
    return (
        <AppLayout>
            <Head title="My list" />
            <h1 className="mb-6 font-serif text-3xl">My list</h1>

            <Form action="/items" method="post" resetOnSuccess className="mb-6 flex gap-2">
                {({ errors, processing }) => (
                    <div className="w-full">
                        <div className="flex gap-2">
                            <input
                                name="name"
                                placeholder="Add an item"
                                autoComplete="off"
                                className="w-full rounded-md border border-gray-300 bg-white px-3 py-2 text-sm outline-none focus:border-gray-900"
                            />
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-700 disabled:opacity-50"
                            >
                                Add
                            </button>
                        </div>
                        {errors.name && <p className="mt-1 text-sm text-red-600">{errors.name}</p>}
                    </div>
                )}
            </Form>

            {items.length === 0 ? (
                <p className="text-sm text-gray-500">Nothing here yet.</p>
            ) : (
                <ul className="divide-y divide-gray-200 rounded-md border border-gray-200 bg-white">
                    {items.map((item) => (
                        <li key={item.id} className="flex items-center justify-between px-4 py-3 text-sm">
                            <span>{item.name}</span>
                            <Link
                                href={`/items/${item.id}`}
                                method="delete"
                                as="button"
                                className="text-gray-400 hover:text-red-600"
                            >
                                Remove
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
