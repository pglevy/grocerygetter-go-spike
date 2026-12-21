import { Link } from '@inertiajs/react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <>
            <div className="flex min-h-screen flex-col items-center justify-center gap-6 px-6">
                <main className="flex items-center gap-4 text-muted-foreground">
                    <span className="border-r pr-4 text-lg font-medium text-foreground">{error.status}</span>
                    <p className="text-sm">{error.message}</p>
                </main>
                <Link href="/" className="text-sm underline">
                    Back to my lists
                </Link>
            </div>
        </>
    );
}
