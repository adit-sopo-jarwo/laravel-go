export interface Loan {
    id: number;
    user_id: number;
    product_id: number;
    quantity: number;
    status: 'pending' | 'approved' | 'rejected' | 'returned';
    user?: { name: string };
    product?: { name: string };
    created_at: string;
}

export interface LoanProduct {
    id: number;
    name: string;
    stock: number;
}
