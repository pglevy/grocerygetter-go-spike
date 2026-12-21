import { router } from '@inertiajs/react';
import { useEffect, useState } from 'react';

/** A change that never reached the server is rolled back on screen, so say why. */
export function SaveFailedNotice() {
    const [failed, setFailed] = useState(false);

    useEffect(() => {
        const fail = (event: Event) => {
            event.preventDefault();
            setFailed(true);
        };
        const unsubscribe = [
            router.on('networkError', fail),
            router.on('httpException', fail),
            router.on('success', () => setFailed(false)),
        ];

        return () => unsubscribe.forEach((remove) => remove());
    }, []);

    if (!failed) {
        return null;
    }

    return (
        <div
            role="alert"
            className="fixed bottom-20 left-1/2 z-40 flex w-[calc(100%-2rem)] max-w-sm -translate-x-1/2 items-start gap-3 rounded-md bg-destructive px-4 py-3 text-sm text-destructive-foreground shadow-lg"
        >
            <span>Couldn't save that change. Check your connection and try again.</span>
            <button type="button" onClick={() => setFailed(false)} className="shrink-0 font-medium">
                Dismiss
            </button>
        </div>
    );
}
