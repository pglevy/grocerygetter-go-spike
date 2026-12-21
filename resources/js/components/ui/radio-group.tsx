import * as RadioGroupPrimitive from '@radix-ui/react-radio-group';

/** A few choices shown side by side, each one a large tap target. */
export function RadioGroup<T extends string>({
    name,
    labelledBy,
    value,
    onValueChange,
    options,
}: {
    name: string;
    labelledBy: string;
    value: T;
    onValueChange: (value: T) => void;
    options: { value: T; label: string }[];
}) {
    return (
        <RadioGroupPrimitive.Root
            aria-labelledby={labelledBy}
            value={value}
            onValueChange={(next) => {
                const option = options.find((o) => o.value === next);
                if (option) {
                    onValueChange(option.value);
                }
            }}
            className="grid grid-flow-col auto-cols-fr gap-2"
        >
            {options.map((option) => (
                <label
                    key={option.value}
                    htmlFor={`${name}-${option.value}`}
                    className="flex h-10 cursor-pointer items-center gap-2 rounded-md border border-input px-3 text-sm"
                >
                    <RadioGroupPrimitive.Item
                        id={`${name}-${option.value}`}
                        value={option.value}
                        className="flex aspect-square h-4 w-4 items-center justify-center rounded-full border border-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                    >
                        <RadioGroupPrimitive.Indicator className="h-2.5 w-2.5 rounded-full bg-primary" />
                    </RadioGroupPrimitive.Item>
                    {option.label}
                </label>
            ))}
        </RadioGroupPrimitive.Root>
    );
}
