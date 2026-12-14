import { Form as InertiaForm, Link } from '@inertiajs/react';
import { formatPriceInput, type Product } from './types';

export default function Form({ product }: { product: Product | null }) {
    const editing = product !== null;
    return (
        <main className="mx-auto max-w-xl px-6 py-12 text-slate-900">
            <Link
                href={editing ? `/products/${product.id}` : '/products'}
                className="text-sm text-blue-700 hover:underline"
            >
                ← Kembali
            </Link>
            <h1 className="mt-6 text-3xl font-bold">{editing ? 'Edit produk' : 'Tambah produk'}</h1>
            <InertiaForm
                action={editing ? `/products/${product.id}` : '/products'}
                method={editing ? 'put' : 'post'}
                className="mt-8 space-y-5"
            >
                {({ errors, processing }) => (
                    <>
                        <div>
                            <label htmlFor="name" className="mb-1 block font-medium">
                                Nama
                            </label>
                            <input
                                id="name"
                                name="name"
                                defaultValue={product?.name ?? ''}
                                required
                                maxLength={255}
                                className="w-full rounded-lg border border-slate-300 px-3 py-2"
                            />
                            {errors.name && <p className="mt-1 text-sm text-red-600">{errors.name}</p>}
                        </div>
                        <div>
                            <label htmlFor="price" className="mb-1 block font-medium">
                                Harga (Rp)
                            </label>
                            <input
                                id="price"
                                name="price"
                                type="number"
                                min="0"
                                step="0.01"
                                defaultValue={product ? formatPriceInput(product.price) : ''}
                                required
                                className="w-full rounded-lg border border-slate-300 px-3 py-2"
                            />
                            <p className="mt-1 text-sm text-slate-500">Contoh: 25000</p>
                            {errors.price && <p className="mt-1 text-sm text-red-600">{errors.price}</p>}
                        </div>
                        <div>
                            <label htmlFor="stock" className="mb-1 block font-medium">
                                Stok
                            </label>
                            <input
                                id="stock"
                                name="stock"
                                type="number"
                                min="0"
                                step="1"
                                defaultValue={product?.stock ?? ''}
                                required
                                className="w-full rounded-lg border border-slate-300 px-3 py-2"
                            />
                            {errors.stock && <p className="mt-1 text-sm text-red-600">{errors.stock}</p>}
                        </div>
                        <button
                            disabled={processing}
                            type="submit"
                            className="rounded-lg bg-slate-900 px-5 py-2 text-white disabled:opacity-50"
                        >
                            {processing ? 'Menyimpan...' : 'Simpan'}
                        </button>
                    </>
                )}
            </InertiaForm>
        </main>
    );
}
