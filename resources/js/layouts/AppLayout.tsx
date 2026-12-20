import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { SharedProps } from '../types';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { name, auth } = usePage<SharedProps>().props;

    return (
        <div className="min-h-screen bg-[#fdfdfc] text-[#1b1b18]">
            <header className="border-b border-gray-200">
                <div className="mx-auto flex max-w-2xl items-center justify-between px-6 py-4">
                    <span className="font-serif text-xl">{name}</span>
                    <div className="flex items-center gap-4 text-sm">
                        <span className="text-gray-600">{auth.user?.name}</span>
                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className="rounded-md border border-gray-300 px-3 py-1.5 hover:bg-gray-50"
                        >
                            Log out
                        </Link>
                    </div>
                </div>
            </header>
            <main className="mx-auto max-w-2xl px-6 py-8">{children}</main>
        </div>
    );
}
