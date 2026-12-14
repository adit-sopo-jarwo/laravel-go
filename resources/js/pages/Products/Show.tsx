import { Link, router } from '@inertiajs/react';
import { formatPrice, type Product } from './types';

export default function Show({ product }: { product: Product }) {
    function destroy() {
        if (window.confirm(`Hapus ${product.name}?`)) router.delete(`/products/${product.id}`);
    }
    return (
        <main className="mx-auto max-w-xl px-6 py-12 text-slate-900">
            <Link href="/products" className="text-sm text-blue-700 hover:underline">
                ← Semua produk
            </Link>
            <h1 className="mt-6 text-3xl font-bold">{product.name}</h1>
            <dl className="mt-8 divide-y divide-slate-200 rounded-xl border border-slate-200 px-5">
                <div className="flex justify-between py-4">
                    <dt className="text-slate-500">Harga</dt>
                    <dd>{formatPrice(product.price)}</dd>
                </div>
                <div className="flex justify-between py-4">
                    <dt className="text-slate-500">Stok</dt>
                    <dd>{product.stock}</dd>
                </div>
            </dl>
            <div className="mt-6 flex gap-3">
                <Link href={`/products/${product.id}/edit`} className="rounded-lg bg-slate-900 px-4 py-2 text-white">
                    Edit
                </Link>
                <button onClick={destroy} className="rounded-lg border border-red-300 px-4 py-2 text-red-700">
                    Hapus
                </button>
            </div>
        </main>
    );
}
