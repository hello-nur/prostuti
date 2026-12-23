import type { StaffAlert } from '@/types';

/** One notification, for a student, parent, teacher or other staff member. */
export interface Message {
    id: number;
    kind: string;
    title_en: string;
    title_bn: string;
    body_en: string;
    body_bn: string;
    url: string | null;
    read_at: string | null;
    created_at: string;
}

/** What the server sends when the bell opens: notices on the student site, alerts in the admin panel. */
export interface BellData {
    messages: Message[];
    unread: number;
    notices?: number;
    alerts?: StaffAlert[];
}

function xsrf() {
    const hit = document.cookie.split('; ').find((c) => c.startsWith('XSRF-TOKEN='));
    return hit ? decodeURIComponent(hit.slice('XSRF-TOKEN='.length)) : '';
}

/** Asks the server for JSON without leaving the page. It gives null when that fails, such as when offline. */
export async function send<T>(method: 'GET' | 'POST' | 'PUT', url: string, body?: unknown): Promise<T | null> {
    try {
        const headers = { 'Content-Type': 'application/json', Accept: 'application/json', 'X-XSRF-TOKEN': xsrf() };
        const request: RequestInit = { method, headers };
        if (method !== 'GET') request.body = JSON.stringify(body ?? {});
        const res = await fetch(url, request);
        if (!res.ok) return null;
        return res.status === 204 ? ({} as T) : ((await res.json()) as T);
    } catch {
        return null;
    }
}

export const markMessage = (id: number, read: boolean) => send<{ unread: number }>('PUT', `/inbox/${id}`, { read });
