import { useForm, usePage } from '@inertiajs/react';
import { TrashIcon } from '@phosphor-icons/react';
import type { FormEvent } from 'react';

import { removeItem } from '../hooks/useItemActions';
import { categories } from '../lib/categories';
import type { Category, Item, ListType } from '../types';
import { Button } from './ui/button';
import { Dialog, DialogContent, DialogTitle } from './ui/dialog';
import { Input } from './ui/input';
import { RadioGroup } from './ui/radio-group';
import { Select } from './ui/select';

const listOptions: { value: ListType; label: string }[] = [
    { value: 'tobuy', label: 'To Buy' },
    { value: 'favorites', label: 'Favorites' },
];

/** An item not yet added, with the name to start from. */
export interface Draft {
    name: string;
}
export function ItemModal({
    editing,
    defaultList,
    onClose,
    onSaved,
}: {
    editing: Item | Draft | null;
    defaultList: ListType;
    onClose: () => void;
    onSaved: () => void;
}) {
    return (
        <Dialog open={editing !== null} onOpenChange={(open) => !open && onClose()}>
            <DialogContent>
                <DialogTitle className="px-6 pb-2 pt-5">
                    {editing && 'id' in editing ? 'Edit Item' : 'Add New Item'}
                </DialogTitle>
                {editing !== null && (
                    <ItemForm
                        item={'id' in editing ? editing : null}
                        startName={editing.name}
                        defaultList={defaultList}
                        onCancel={onClose}
                        onSaved={onSaved}
                    />
                )}
            </DialogContent>
        </Dialog>
    );
}

function ItemForm({
    item,
    startName,
    defaultList,
    onCancel,
    onSaved,
}: {
    item: Item | null;
    startName: string;
    defaultList: ListType;
    onCancel: () => void;
    onSaved: () => void;
}) {
    const form = useForm<{ name: string; category: Category; note: string; list_type: ListType }>({
        name: startName,
        category: item?.category ?? 'produce',
        note: item?.note ?? '',
        list_type: item?.list_type ?? defaultList,
    });

    const { categoryOrder } = usePage<{ categoryOrder: Category[] }>().props;
    const categoryOptions = categoryOrder.map((value) => ({ value, label: categories[value].label }));

    function submit(event: FormEvent) {
        event.preventDefault();
        const options = { preserveScroll: true, onSuccess: onSaved };

        if (item) {
            form.patch(`/items/${item.id}`, options);
        } else {
            form.post('/items', options);
        }
    }

    function destroy() {
        if (item && window.confirm('Are you sure you want to delete this item?')) {
            removeItem(item);
            onCancel();
        }
    }

    return (
        <form onSubmit={submit} className="flex min-h-0 flex-1 flex-col">
            <div className="grid flex-1 content-start gap-3 overflow-y-auto overscroll-contain px-6 py-3">
                <div className="grid gap-2">
                    <label htmlFor="item-name" className="text-sm font-medium">
                        Item Name
                    </label>
                    <Input
                        id="item-name"
                        placeholder="Enter item name"
                        autoComplete="off"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                        required
                        autoFocus
                    />
                    {form.errors.name && <p className="text-sm text-destructive">{form.errors.name}</p>}
                </div>

                <div className="grid gap-2">
                    <label htmlFor="item-note" className="text-sm font-medium">
                        Note (Optional)
                    </label>
                    <Input
                        id="item-note"
                        placeholder="Add details like quantity, brand, etc."
                        autoComplete="off"
                        value={form.data.note}
                        onChange={(e) => form.setData('note', e.target.value)}
                    />
                    {form.errors.note && <p className="text-sm text-destructive">{form.errors.note}</p>}
                </div>

                <div className="grid gap-2">
                    <label htmlFor="item-category" className="text-sm font-medium">
                        Category
                    </label>
                    <Select
                        id="item-category"
                        value={form.data.category}
                        onValueChange={(category) => form.setData('category', category)}
                        options={categoryOptions}
                    />
                    {form.errors.category && <p className="text-sm text-destructive">{form.errors.category}</p>}
                </div>

                {!item && (
                    <div className="grid gap-2">
                        <span id="item-list-label" className="text-sm font-medium">
                            Add to List
                        </span>
                        <RadioGroup
                            name="item-list"
                            labelledBy="item-list-label"
                            value={form.data.list_type}
                            onValueChange={(list) => form.setData('list_type', list)}
                            options={listOptions}
                        />
                    </div>
                )}
            </div>

            {/* Outside the scrolling part, so these are always just above the keyboard. */}
            <div className="flex shrink-0 gap-2 border-t px-6 py-3">
                {item && (
                    <Button
                        variant="outline"
                        onClick={destroy}
                        aria-label="Delete"
                        className="text-destructive hover:text-destructive"
                    >
                        <TrashIcon />
                        <span className="hidden sm:inline">Delete</span>
                    </Button>
                )}
                <Button variant="outline" onClick={onCancel} className="flex-1 sm:ml-auto sm:flex-none">
                    Cancel
                </Button>
                <Button type="submit" disabled={form.processing} className="flex-1 sm:flex-none">
                    {item ? 'Update Item' : 'Add Item'}
                </Button>
            </div>
        </form>
    );
}
