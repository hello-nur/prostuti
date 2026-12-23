import Icon from '@/components/Icon';
import { t } from '@/lib/lang';

/** How to get a free Groq key. Shown on the profile and wherever AI needs one. */
export default function AIKeySteps() {
    return (
        <ol className="mt-4 list-decimal space-y-1.5 pl-5 text-sm">
            <li>
                {t('First open')}{' '}
                <a
                    href="https://console.groq.com/keys"
                    target="_blank"
                    rel="noopener noreferrer"
                    className="font-medium text-pri underline"
                >
                    console.groq.com/keys
                    <Icon name="external" className="ml-0.5 inline size-3.5 align-[-2px]" />
                </a>{' '}
                {t('and sign in with Google')}
            </li>
            <li>{t('Click “Create API Key”, give it any name, and copy the key (it starts with gsk_)')}</li>
            <li>{t('Paste it in the Groq box under “Your AI key” on your profile, and press Save')}</li>
            <li className="text-mute">{t('If you are under 18, ask a parent to make the key with you.')}</li>
        </ol>
    );
}
