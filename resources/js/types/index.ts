export interface User {
    id: number;
    name: string;
    email: string;
}

export type Category = 'produce' | 'dairy' | 'meat' | 'bakery' | 'frozen' | 'pantry' | 'household';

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
