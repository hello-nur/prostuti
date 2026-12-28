export {};

/** What engine.js draws; its opening note says what each option does. */
export interface LabOptions {
    lang: 'bn' | 'en';
    stage: LabStage;
    negative: number;
    readings?: number;
    subjects: LabSubject[];
    onTry: (subject: string, experiment: string) => Promise<LabLeft>;
    onMore?: () => void;
    moreText?: string;
}

export type LabStage = 'ssc' | 'hsc' | 'adm';

/** How many practices are left today in each subject; null is no limit. */
export type LabLeft = Record<string, number | null>;

export interface LabSubject {
    key: string;
    name: [string, string];
    left: number | null;
    experiments: { key: string; name: [string, string]; items: unknown[]; viva?: unknown[]; guide?: unknown }[];
}

declare global {
    interface Window {
        /** The measuring experiments, which engine.js calls with its helpers. */
        ProstutiLabMeasure: (kit: unknown) => Record<string, unknown>;
        ProstutiLab: (three: unknown) => {
            mount: (host: HTMLElement, options: LabOptions) => { destroy: () => void };
        };
    }
}
