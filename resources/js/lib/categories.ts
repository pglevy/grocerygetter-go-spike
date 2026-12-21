import {
    BreadIcon,
    CarrotIcon,
    CheeseIcon,
    HamburgerIcon,
    HouseIcon,
    JarIcon,
    SnowflakeIcon,
} from '@phosphor-icons/react';

// Class names are spelled out in full so Tailwind can find them.
export const categories = {
    produce: { label: 'Produce', Icon: CarrotIcon, badge: 'bg-green-100 text-green-600' },
    dairy: { label: 'Dairy', Icon: CheeseIcon, badge: 'bg-blue-100 text-blue-600' },
    meat: { label: 'Meat', Icon: HamburgerIcon, badge: 'bg-red-100 text-red-600' },
    bakery: { label: 'Bakery', Icon: BreadIcon, badge: 'bg-yellow-100 text-yellow-600' },
    frozen: { label: 'Frozen', Icon: SnowflakeIcon, badge: 'bg-blue-100 text-blue-600' },
    pantry: { label: 'Pantry', Icon: JarIcon, badge: 'bg-yellow-100 text-yellow-600' },
    household: { label: 'Household', Icon: HouseIcon, badge: 'bg-purple-100 text-purple-600' },
} as const;
