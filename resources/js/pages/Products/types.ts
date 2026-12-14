export interface Product {
    id: number;
    name: string;
    price: string;
    stock: number;
    created_at: string;
    updated_at: string;
}

export const formatPrice = (price: string) =>
    new Intl.NumberFormat('id-ID', {
        style: 'currency',
        currency: 'IDR',
        minimumFractionDigits: 0,
        maximumFractionDigits: 2,
    }).format(Number(price));

export const formatPriceInput = (price: string) =>
    price.includes('.') ? price.replace(/0+$/, '').replace(/\.$/, '') : price;
