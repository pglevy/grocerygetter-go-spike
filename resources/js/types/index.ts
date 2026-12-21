export interface User {
    id: number;
    name: string;
    email: string;
}

export const categoryLabels = {
    produce: 'Produce',
    dairy: 'Dairy',
    meat: 'Meat',
    bakery: 'Bakery',
    frozen: 'Frozen',
    pantry: 'Pantry',
    household: 'Household',
} as const;

export type Category = keyof typeof categoryLabels;

export type ListType = 'tobuy' | 'favorites';

export interface Item {
    id: number;
    name: string;
    category: Category;
    list_type: ListType;
    note: string | null;
    purchased: boolean;
}

export interface SharedProps {
    name: string;
    auth: { user: User | null };
    [key: string]: unknown;
}
