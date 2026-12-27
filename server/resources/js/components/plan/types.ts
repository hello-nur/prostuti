export interface PlanLength {
    key: 'month' | 'quarter' | 'year';
    days: number;
    /** In taka. */
    amount: number;
}

export interface PayWay {
    key: 'bkash' | 'nagad' | 'bank';
    number: string;
    note_en: string;
    note_bn: string;
}

export interface PlanFeature {
    key: string;
    /** Whether free and paid are numbers, or 0 and 1 for no and yes. */
    count: boolean;
    /** Whether 0 means no limit. */
    no_limit: boolean;
    free: number;
    paid: number;
}

export type PaymentStatus = 'waiting' | 'approved' | 'refused' | 'refunded';

export interface PlanPayment {
    id: number;
    days: number;
    amount: number;
    method: PayWay['key'];
    trx_id: string;
    status: PaymentStatus;
    note: string | null;
    sent_at: string;
    mine: boolean;
}

/** Everything the server sends about a person's plan. */
export interface PlanView {
    plan: 'student' | 'teacher';
    until: string | null;
    can_pay: boolean;
    lengths: PlanLength[];
    ways: PayWay[];
    features: PlanFeature[];
    refund_days: number;
    payments: PlanPayment[];
    post_to: string;
}
