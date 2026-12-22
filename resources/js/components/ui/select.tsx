import { CaretDownIcon, CheckIcon } from '@phosphor-icons/react';
import * as SelectPrimitive from '@radix-ui/react-select';

/** A labelled choice between a few options. */
export function Select<T extends string>({
    id,
    value,
    onValueChange,
    options,
}: {
    id: string;
    value: T;
    onValueChange: (value: T) => void;
    options: { value: T; label: string }[];
}) {
    return (
        <SelectPrimitive.Root
            value={value}
            onValueChange={(next) => {
                const option = options.find((o) => o.value === next);
                if (option) {
                    onValueChange(option.value);
                }
            }}
        >
            <SelectPrimitive.Trigger
                id={id}
                className="flex h-10 w-full items-center justify-between rounded-md border border-input bg-background px-3 py-2 text-base sm:text-sm focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2"
            >
                <SelectPrimitive.Value />
                <SelectPrimitive.Icon>
                    <CaretDownIcon className="h-4 w-4 opacity-50" />
                </SelectPrimitive.Icon>
            </SelectPrimitive.Trigger>
            <SelectPrimitive.Portal>
                <SelectPrimitive.Content
                    position="popper"
                    sideOffset={4}
                    className="z-50 max-h-96 w-[var(--radix-select-trigger-width)] overflow-hidden rounded-md border bg-popover text-popover-foreground shadow-md"
                >
                    <SelectPrimitive.Viewport className="p-1">
                        {options.map((option) => (
                            <SelectPrimitive.Item
                                key={option.value}
                                value={option.value}
                                className="relative flex w-full cursor-default select-none items-center rounded-sm py-1.5 pl-8 pr-2 text-sm outline-none focus:bg-accent focus:text-accent-foreground"
                            >
                                <span className="absolute left-2 flex h-3.5 w-3.5 items-center justify-center">
                                    <SelectPrimitive.ItemIndicator>
                                        <CheckIcon className="h-4 w-4" />
                                    </SelectPrimitive.ItemIndicator>
                                </span>
                                <SelectPrimitive.ItemText>{option.label}</SelectPrimitive.ItemText>
                            </SelectPrimitive.Item>
                        ))}
                    </SelectPrimitive.Viewport>
                </SelectPrimitive.Content>
            </SelectPrimitive.Portal>
        </SelectPrimitive.Root>
    );
}
