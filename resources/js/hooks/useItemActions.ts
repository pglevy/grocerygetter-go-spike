import { router } from '@inertiajs/react';

import type { Item } from '../types';

const options = { preserveScroll: true };

/** Changes the list on screen right away; Inertia rolls it back if the request fails. */
function change(update: (items: Item[]) => Item[]) {
    return router.optimistic<{ items: Item[] }>((props) => ({ items: update(props.items) }));
}

export const sameName = (a: string, b: string) => a.toLowerCase() === b.toLowerCase();

export function togglePurchased(item: Item) {
    const visit = change((items) => items.map((i) => (i.id === item.id ? { ...i, purchased: !item.purchased } : i)));

    if (item.purchased) {
        visit.delete(`/items/${item.id}/purchase`, options);
    } else {
        visit.post(`/items/${item.id}/purchase`, {}, options);
    }
}

export function removeItem(item: Item) {
    change((items) => items.filter((i) => i.id !== item.id)).delete(`/items/${item.id}`, options);
}

export function clearPurchased() {
    change((items) => items.filter((i) => !(i.list_type === 'tobuy' && i.purchased))).delete(
        '/purchased-items',
        options,
    );
}

export function addToCart(favorite: Item) {
    // A negative id marks a row the server hasn't saved yet.
    const pending: Item = { ...favorite, id: -Date.now(), list_type: 'tobuy', purchased: false };

    change((items) => [...items, pending]).post(`/items/${favorite.id}/cart`, {}, options);
}

export function removeFromCart(favorite: Item) {
    change((items) =>
        items.filter((i) => !(i.list_type === 'tobuy' && !i.purchased && sameName(i.name, favorite.name))),
    ).delete(`/items/${favorite.id}/cart`, options);
}
