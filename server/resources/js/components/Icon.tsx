const paths = {
    sun: 'M12 16.5a4.5 4.5 0 1 0 0-9 4.5 4.5 0 0 0 0 9ZM12 2.5v2M12 19.5v2M2.5 12h2M19.5 12h2M5.3 5.3l1.4 1.4M17.3 17.3l1.4 1.4M18.7 5.3l-1.4 1.4M6.7 17.3l-1.4 1.4',
    moon: 'M20 14.5A8.5 8.5 0 0 1 9.5 4a8.5 8.5 0 1 0 10.5 10.5Z',
    home: 'M3 10.5 12 3l9 7.5M5.5 9v11.5h13V9M10 20.5v-6h4v6',
    timer: 'M12 21a8 8 0 1 0 0-16 8 8 0 0 0 0 16ZM12 9v4l2.5 2.5M9.5 2.5h5',
    book: 'M4 5.5A2.5 2.5 0 0 1 6.5 3H20v15H6.5A2.5 2.5 0 0 0 4 20.5v-15ZM4 20.5A2.5 2.5 0 0 0 6.5 23H20v-5M8.5 8h7M8.5 11.5h5',
    pen: 'M14.5 4.5l5 5L8 21H3v-5L14.5 4.5ZM12.5 6.5l5 5',
    sparkles:
        'M10 3.5l1.6 4.4L16 9.5l-4.4 1.6L10 15.5l-1.6-4.4L4 9.5l4.4-1.6L10 3.5ZM18 14l.8 2.2L21 17l-2.2.8L18 20l-.8-2.2L15 17l2.2-.8L18 14Z',
    chat: 'M4 5h16v11H9l-5 4V5ZM8.5 9.5h7M8.5 12.5h4',
    mic: 'M12 3a3 3 0 0 0-3 3v6a3 3 0 0 0 6 0V6a3 3 0 0 0-3-3ZM5.5 11a6.5 6.5 0 0 0 13 0M12 17.5V21M8.5 21h7',
    list: 'M9 6h11M9 12h11M9 18h11M4.5 6h.01M4.5 12h.01M4.5 18h.01',
    chart: 'M4 20V10M10 20V4M16 20v-7M21 20H3',
    bookmark: 'M6 3h12v18l-6-4.5L6 21V3Z',
    grid: 'M4 4h6.5v6.5H4V4ZM13.5 4H20v6.5h-6.5V4ZM4 13.5h6.5V20H4v-6.5ZM13.5 13.5H20V20h-6.5v-6.5Z',
    user: 'M12 12a4.5 4.5 0 1 0 0-9 4.5 4.5 0 0 0 0 9ZM3.5 21a8.5 8.5 0 0 1 17 0',
    shield: 'M12 3l8 3v6c0 4.5-3.4 8.2-8 9-4.6-.8-8-4.5-8-9V6l8-3ZM9 12l2 2 4-4',
    logout: 'M15 4h4v16h-4M10 8l-4 4 4 4M6 12h11',
    chevron: 'M6 9l6 6 6-6',
    close: 'M6 6l12 12M18 6 6 18',
    trophy: 'M8 4h8v5a4 4 0 0 1-8 0V4ZM8 6H4.5v1.5A3.5 3.5 0 0 0 8 11M16 6h3.5v1.5A3.5 3.5 0 0 1 16 11M12 13v4M8.5 21h7M9.5 17h5v4h-5v-4Z',
    bell: 'M6 16V11a6 6 0 1 1 12 0v5l1.5 2h-15L6 16ZM10 20.5a2 2 0 0 0 4 0',
    award: 'M12 14a5.5 5.5 0 1 0 0-11 5.5 5.5 0 0 0 0 11ZM8.5 13 7 21l5-2.5 5 2.5-1.5-8M10 8.5l1.5 1.5 3-3',
    calendar: 'M4 6h16v15H4V6ZM4 10.5h16M8.5 3.5v4M15.5 3.5v4M8 14h2M14 14h2M8 17.5h2',
    megaphone: 'M4 10v4h3l8 4.5v-13L7 10H4ZM18 9.5a3.5 3.5 0 0 1 0 5M7 14l1.5 6h2.5L10 15',
    upload: 'M12 15V4M7.5 8.5 12 4l4.5 4.5M4 15v5h16v-5',
    search: 'M10.5 18a7.5 7.5 0 1 0 0-15 7.5 7.5 0 0 0 0 15ZM16 16l5 5',
    plus: 'M12 5v14M5 12h14',
    key: 'M8 15a4 4 0 1 0 0-8 4 4 0 0 0 0 8ZM11.5 11H21M18 11v3.5M15 11v2.5',
    external: 'M14 4h6v6M20 4l-9 9M18 14v6H4V6h6',
    eye: 'M2.5 12S6 5 12 5s9.5 7 9.5 7-3.5 7-9.5 7-9.5-7-9.5-7ZM12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6Z',
    eyeOff: 'M3 3l18 18M10.6 5.1A9.7 9.7 0 0 1 12 5c6 0 9.5 7 9.5 7a16 16 0 0 1-2.6 3.4M6.6 6.6C3.9 8.3 2.5 12 2.5 12s3.5 7 9.5 7c1.8 0 3.3-.6 4.6-1.4M9.9 9.9a3 3 0 0 0 4.2 4.2',
    phone: 'M7.5 2.5h9v19h-9v-19ZM11 18.5h2',
    mail: 'M3.5 5.5h17v13h-17v-13ZM3.5 6l8.5 7 8.5-7',
    check: 'M4.5 12.5 9.5 17.5 19.5 6.5',
    arrow: 'M4 12h15M13.5 6.5 19 12l-5.5 5.5',
    lock: 'M5.5 10.5h13v10h-13v-10ZM8.5 10.5V7a3.5 3.5 0 0 1 7 0v3.5M12 14.5v2.5',
    offline:
        'M3 3l18 18M8.5 16a5 5 0 0 1 7 0M5 12.5a10 10 0 0 1 4.2-2.4M19 12.5a10 10 0 0 0-3-1.9M2 9a15 15 0 0 1 4.3-2.6M22 9A15 15 0 0 0 11 5.1M12 20h.01',
    refresh: 'M20 11a8 8 0 0 0-14.6-4.5M4 4v4.5h4.5M4 13a8 8 0 0 0 14.6 4.5M20 20v-4.5h-4.5',
} as const;

export type IconName = keyof typeof paths;

export default function Icon({ name, className = 'size-5' }: { name: IconName; className?: string }) {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.75}
            strokeLinecap="round"
            strokeLinejoin="round"
            className={`shrink-0 ${className}`}
            aria-hidden="true"
        >
            <path d={paths[name]} />
        </svg>
    );
}
