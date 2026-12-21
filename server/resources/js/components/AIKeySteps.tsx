import Icon from '@/components/Icon';

/** How to get a free Groq key (recommended) or a Gemini key. Shared with the profile page. */
export default function AIKeySteps() {
    return (
        <div className="mt-4 space-y-3 text-sm">
            <div>
                <p className="font-semibold">Recommended: Groq (fast, free) · প্রস্তাবিত: Groq</p>
                <ol className="mt-1 list-decimal space-y-1 pl-5">
                    <li>
                        Open{' '}
                        <a
                            href="https://console.groq.com/keys"
                            target="_blank"
                            rel="noopener noreferrer"
                            className="font-medium text-pri underline"
                        >
                            console.groq.com/keys
                            <Icon name="external" className="ml-0.5 inline size-3.5 align-[-2px]" />
                        </a>{' '}
                        and sign in with Google · Google দিয়ে সাইন ইন করো
                    </li>
                    <li>Click “Create API Key”, give it any name, and copy the key (it starts with gsk_)</li>
                    <li>Paste it in the Groq box under “Your AI key” on your profile, and press Save</li>
                </ol>
            </div>
            <p className="text-mute">
                Optional backup: a Google Gemini key (starts with AIza) from{' '}
                <a
                    href="https://aistudio.google.com/apikey"
                    target="_blank"
                    rel="noopener noreferrer"
                    className="font-medium text-pri underline"
                >
                    aistudio.google.com/apikey
                    <Icon name="external" className="ml-0.5 inline size-3.5 align-[-2px]" />
                </a>
                . The tutor uses Groq first and switches to Gemini when Groq is busy.
            </p>
        </div>
    );
}
