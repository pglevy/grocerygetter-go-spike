import { useEffect, useState } from 'react';

/**
 * The part of the window that's actually on screen. Phone keyboards cover the page
 * without resizing it, so CSS heights alone can't stay above them.
 */
export function useVisibleArea() {
    const [area, setArea] = useState<{ top: number; height: number } | null>(null);

    useEffect(() => {
        const viewport = window.visualViewport;
        if (!viewport) {
            return;
        }

        const update = () => setArea({ top: viewport.offsetTop, height: viewport.height });
        update();
        viewport.addEventListener('resize', update);
        viewport.addEventListener('scroll', update);

        return () => {
            viewport.removeEventListener('resize', update);
            viewport.removeEventListener('scroll', update);
        };
    }, []);

    return area;
}
