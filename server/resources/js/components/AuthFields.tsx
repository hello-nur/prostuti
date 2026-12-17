import { type ReactNode, useId, useState } from 'react';
import Icon from '@/components/Icon';

const box =
    'flex items-center rounded-xl border border-line bg-card transition focus-within:border-pri focus-within:ring-2 focus-within:ring-pri/20 has-[[aria-invalid=true]]:border-bad';
const input =
    'w-full min-w-0 bg-transparent px-3 py-3 text-base text-ink outline-none placeholder:text-mute/70 sm:text-sm';

export function FieldError({ message }: { message?: string }) {
    if (!message) return null;

    return (
        <p role="alert" className="mt-1.5 text-sm text-bad">
            {message}
        </p>
    );
}

interface FieldProps {
    name: string;
    label: ReactNode;
    error?: string;
    hint?: ReactNode;
    aside?: ReactNode;
    defaultValue?: string;
    autoFocus?: boolean;
}

export function TextField({
    type = 'text',
    autoComplete,
    inputMode,
    placeholder,
    readOnly,
    ...props
}: FieldProps & {
    type?: string;
    autoComplete?: string;
    inputMode?: 'text' | 'email' | 'tel' | 'numeric';
    placeholder?: string;
    readOnly?: boolean;
}) {
    const id = useId();

    return (
        <div>
            <div className="mb-1.5 flex items-baseline justify-between gap-3">
                <label htmlFor={id} className="text-sm font-medium text-ink">
                    {props.label}
                </label>
                {props.aside}
            </div>
            <div className={box}>
                <input
                    id={id}
                    name={props.name}
                    type={type}
                    autoComplete={autoComplete}
                    inputMode={inputMode}
                    placeholder={placeholder}
                    defaultValue={props.defaultValue}
                    autoFocus={props.autoFocus}
                    readOnly={readOnly}
                    aria-invalid={!!props.error}
                    className={`${input} ${readOnly ? 'text-mute' : ''}`}
                />
            </div>
            {props.hint && !props.error && <p className="mt-1.5 text-xs text-mute">{props.hint}</p>}
            <FieldError message={props.error} />
        </div>
    );
}

/** A Bangladeshi mobile number: the +88 country code is shown, so students type the 11 digits they know. */
export function PhoneField(props: FieldProps) {
    const id = useId();

    return (
        <div>
            <label htmlFor={id} className="mb-1.5 block text-sm font-medium text-ink">
                {props.label}
            </label>
            <div className={box}>
                <span className="flex items-center gap-1.5 border-r border-line py-3 pr-3 pl-3 text-sm font-medium text-mute">
                    <Icon name="phone" className="size-4" />
                    +88
                </span>
                <input
                    id={id}
                    name={props.name}
                    type="tel"
                    inputMode="tel"
                    autoComplete="tel-national"
                    placeholder="01XXXXXXXXX"
                    maxLength={16}
                    defaultValue={props.defaultValue}
                    autoFocus={props.autoFocus}
                    aria-invalid={!!props.error}
                    className={`${input} tracking-wide`}
                />
            </div>
            {props.hint && !props.error && <p className="mt-1.5 text-xs text-mute">{props.hint}</p>}
            <FieldError message={props.error} />
        </div>
    );
}

export function PasswordField({ autoComplete = 'current-password', ...props }: FieldProps & { autoComplete?: string }) {
    const id = useId();
    const [shown, setShown] = useState(false);

    return (
        <div>
            <div className="mb-1.5 flex items-baseline justify-between gap-3">
                <label htmlFor={id} className="text-sm font-medium text-ink">
                    {props.label}
                </label>
                {props.aside}
            </div>
            <div className={box}>
                <input
                    id={id}
                    name={props.name}
                    type={shown ? 'text' : 'password'}
                    autoComplete={autoComplete}
                    autoFocus={props.autoFocus}
                    aria-invalid={!!props.error}
                    className={input}
                />
                <button
                    type="button"
                    onClick={() => setShown((s) => !s)}
                    aria-label={shown ? 'Hide password' : 'Show password'}
                    aria-pressed={shown}
                    className="mr-1 grid size-10 shrink-0 place-items-center rounded-lg text-mute transition hover:bg-pri-soft hover:text-ink focus-visible:outline-2 focus-visible:outline-pri"
                >
                    <Icon name={shown ? 'eyeOff' : 'eye'} className="size-5" />
                </button>
            </div>
            {props.hint && !props.error && <p className="mt-1.5 text-xs text-mute">{props.hint}</p>}
            <FieldError message={props.error} />
        </div>
    );
}

/** The six digits of a texted code, spaced like the boxes on an answer sheet. */
export function CodeField({ error, autoFocus = true }: { error?: string; autoFocus?: boolean }) {
    const id = useId();

    return (
        <div>
            <label htmlFor={id} className="mb-1.5 block text-sm font-medium text-ink">
                6-digit code <span className="font-normal text-mute">· কোড</span>
            </label>
            <input
                id={id}
                name="code"
                inputMode="numeric"
                autoComplete="one-time-code"
                pattern="[0-9]{6}"
                maxLength={6}
                autoFocus={autoFocus}
                aria-invalid={!!error}
                placeholder="••••••"
                className="w-full rounded-xl border border-line bg-card px-3 py-3.5 text-center font-mono text-3xl tracking-[0.55em] text-ink outline-none transition placeholder:text-line focus:border-pri focus:ring-2 focus:ring-pri/20 aria-[invalid=true]:border-bad"
            />
            <FieldError message={error} />
        </div>
    );
}

export function SubmitButton({ children, processing }: { children: ReactNode; processing: boolean }) {
    return (
        <button className="btn-omr group w-full py-3.5 text-base" disabled={processing} aria-busy={processing}>
            {processing ? (
                <span className="size-5 animate-spin rounded-full border-2 border-current border-t-transparent" />
            ) : (
                <>
                    {children}
                    <Icon name="arrow" className="size-4 transition group-hover:translate-x-0.5" />
                </>
            )}
        </button>
    );
}

export function GoogleMark() {
    return (
        <svg viewBox="0 0 48 48" className="size-5" aria-hidden="true">
            <path
                fill="#FFC107"
                d="M43.6 20.5H42V20H24v8h11.3C33.7 32.7 29.2 36 24 36c-6.6 0-12-5.4-12-12s5.4-12 12-12c3.1 0 5.8 1.2 7.9 3.1l5.7-5.7C34 6.1 29.3 4 24 4 12.9 4 4 12.9 4 24s8.9 20 20 20 20-8.9 20-20c0-1.3-.1-2.4-.4-3.5z"
            />
            <path
                fill="#FF3D00"
                d="m6.3 14.7 6.6 4.8C14.7 15.1 19 12 24 12c3.1 0 5.8 1.2 7.9 3.1l5.7-5.7C34 6.1 29.3 4 24 4 16.3 4 9.7 8.3 6.3 14.7z"
            />
            <path
                fill="#4CAF50"
                d="M24 44c5.2 0 9.9-2 13.4-5.2l-6.2-5.2C29.2 35.1 26.7 36 24 36c-5.2 0-9.6-3.3-11.3-8l-6.5 5C9.5 39.6 16.2 44 24 44z"
            />
            <path
                fill="#1976D2"
                d="M43.6 20.5H42V20H24v8h11.3c-.8 2.2-2.2 4.2-4.1 5.6l6.2 5.2C37 39.2 44 34 44 24c0-1.3-.1-2.4-.4-3.5z"
            />
        </svg>
    );
}
