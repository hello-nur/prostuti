import { lazy, Suspense } from 'react';

interface Props {
    text: string;
    className?: string;
}

const Plain = ({ text, className = '' }: Props) => <span className={`whitespace-pre-line ${className}`}>{text}</span>;

const MathText = lazy(() => import('@/components/MathText').catch(() => ({ default: Plain })));

/**
 * MathText for the front page, which loads the code for math only when a question has some: it is a fifth of all the
 * page's code, and most visitors' first questions need none. Without that code the text stays as it was typed.
 */
export default function QuestionText(props: Props) {
    if (!props.text.includes('$')) return <Plain {...props} />;

    return (
        <Suspense fallback={<Plain {...props} className={`invisible ${props.className ?? ''}`} />}>
            <MathText {...props} />
        </Suspense>
    );
}
