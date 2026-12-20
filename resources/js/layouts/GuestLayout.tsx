import type { ReactNode } from 'react';

export default function GuestLayout({ title, children }: { title: string; children: ReactNode }) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-[#fdfdfc] px-6 text-[#1b1b18]">
            <main className="w-full max-w-sm">
                <h1 className="mb-6 font-serif text-3xl">{title}</h1>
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
            <input
                name={name}
                type={type}
                autoComplete={autoComplete}
                className="w-full rounded-md border border-gray-300 bg-white px-3 py-2 text-sm outline-none focus:border-gray-900"
            />
            {error && <span className="mt-1 block text-sm text-red-600">{error}</span>}
        </label>
    );
}

export function SubmitButton({ processing, children }: { processing: boolean; children: ReactNode }) {
    return (
        <button
            type="submit"
            disabled={processing}
            className="w-full rounded-md bg-gray-900 px-3 py-2 text-sm font-medium text-white hover:bg-gray-700 disabled:opacity-50"
        >
            {children}
        </button>
    );
}
