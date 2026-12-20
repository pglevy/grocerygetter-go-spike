export interface User {
    id: number;
    name: string;
    email: string;
}

export interface Item {
    id: number;
    name: string;
}

export interface SharedProps {
    name: string;
    auth: { user: User | null };
    [key: string]: unknown;
}
