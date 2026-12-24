import { router, usePage } from '@inertiajs/react';
import { DownloadSimpleIcon, ListIcon, MagnifyingGlassIcon, PlusIcon, SignOutIcon } from '@phosphor-icons/react';
import * as DropdownMenu from '@radix-ui/react-dropdown-menu';

import type { SharedProps } from '../types';
import { Logo } from './Logo';
import { Button } from './ui/button';
import { Input } from './ui/input';

export function AppHeader({
    search,
    onSearch,
    onAdd,
}: {
    search: string;
    onSearch: (search: string) => void;
    onAdd: () => void;
}) {
    const { auth } = usePage<SharedProps>().props;

    return (
        <header className="bg-background">
            <nav className="mx-auto flex max-w-2xl items-center justify-between p-4">
                <Logo />
                <div className="flex items-center gap-2">
                    <Button variant="ghost" size="icon" onClick={onAdd} aria-label="Add item">
                        <PlusIcon />
                    </Button>
                    <DropdownMenu.Root>
                        <DropdownMenu.Trigger asChild>
                            <Button variant="ghost" size="icon" aria-label="Menu">
                                <ListIcon />
                            </Button>
                        </DropdownMenu.Trigger>
                        <DropdownMenu.Portal>
                            <DropdownMenu.Content
                                align="end"
                                className="z-50 min-w-40 rounded-md border bg-popover p-1 text-popover-foreground shadow-md"
                            >
                                <DropdownMenu.Label className="px-2 py-1.5 text-xs text-muted-foreground">
                                    {auth.user?.email}
                                </DropdownMenu.Label>
                                <DropdownMenu.Separator className="-mx-1 my-1 h-px bg-border" />
                                <DropdownMenu.Item
                                    asChild
                                    className="flex cursor-default items-center gap-2 rounded-sm px-2 py-1.5 text-sm outline-none focus:bg-accent focus:text-accent-foreground"
                                >
                                    <a href="/favorites/export" download>
                                        <DownloadSimpleIcon size={16} />
                                        Download favorites
                                    </a>
                                </DropdownMenu.Item>
                                <DropdownMenu.Item
                                    onSelect={() => router.post('/logout')}
                                    className="flex cursor-default items-center gap-2 rounded-sm px-2 py-1.5 text-sm outline-none focus:bg-accent focus:text-accent-foreground"
                                >
                                    <SignOutIcon size={16} />
                                    Log out
                                </DropdownMenu.Item>
                            </DropdownMenu.Content>
                        </DropdownMenu.Portal>
                    </DropdownMenu.Root>
                </div>
            </nav>
            <div className="mx-auto max-w-2xl px-4 pb-4">
                <div className="relative">
                    <MagnifyingGlassIcon
                        className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground"
                        size={18}
                    />
                    <Input
                        type="search"
                        aria-label="Search items"
                        placeholder="Search items..."
                        value={search}
                        onChange={(e) => onSearch(e.target.value)}
                        className="bg-muted/50 pl-10"
                    />
                </div>
            </div>
        </header>
    );
}
