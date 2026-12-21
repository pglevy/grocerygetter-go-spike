import type { ReactNode } from 'react';

import { Logo } from '../components/Logo';
import { Button } from '../components/ui/button';
import { Input } from '../components/ui/input';

export default function GuestLayout({ title, children }: { title: string; children: ReactNode }) {
    return (
        <div className="flex min-h-screen items-center justify-center px-6 py-8">
            <main className="w-full max-w-sm">
                <div className="mb-8 flex flex-col items-center gap-2">
                    <Logo />
                    <p className="text-sm text-muted-foreground">Finally, grocery lists that work</p>
                </div>
                <h1 className="mb-6 text-2xl font-semibold">{title}</h1>
                {children}
            </main>
        </div>
    );
}

export function Field({
    label,
    name,
    type = 'text',
    error,
    autoComplete,
}: {
    label: string;
    name: string;
    type?: string;
    error?: string;
    autoComplete?: string;
}) {
    return (
        <label className="block text-sm">
            <span className="mb-1 block font-medium">{label}</span>
            <Input name={name} type={type} autoComplete={autoComplete} />
            {error && <span className="mt-1 block text-sm text-destructive">{error}</span>}
        </label>
    );
}

export function SubmitButton({ processing, children }: { processing: boolean; children: ReactNode }) {
    return (
        <Button type="submit" disabled={processing} className="w-full">
            {children}
        </Button>
    );
}
