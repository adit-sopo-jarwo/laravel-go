import { Link } from "@inertiajs/react";
import { formatPrice, type Product } from "./types";

export default function Index({
    products,
}: {
    products: Product[];
}) {
    return (
        <main className="mx-auto max-w-5xl px-6 py-12 text-slate-900">
            <div className="mb-8 flex items-center justify-between gap-4">
                <div>
                    <h1 className="text-3xl font-bold">
                        Produk
                    </h1>
                    <p className="mt-1 text-slate-500">
                        Kelola daftar produk.
                    </p>
                </div>
                <Link
                    href="/products/create"
                    className="rounded-lg bg-slate-900 px-4 py-2 text-white"
                >
                    Tambah produk
                </Link>
            </div>
            {products.length === 0 ? (
                <p className="rounded-xl border border-slate-200 p-8 text-center text-slate-500">
                    Belum ada produk.
                </p>
            ) : (
                <div className="overflow-x-auto rounded-xl border border-slate-200">
                    <table className="w-full text-left">
                        <thead className="bg-slate-50 text-sm text-slate-500">
                            <tr>
                                <th className="p-4">
                                    Nama
                                </th>
                                <th className="p-4">
                                    Harga
                                </th>
                                <th className="p-4">
                                    Stok
                                </th>
                                <th className="p-4">
                                    Aksi
                                </th>
                            </tr>
                        </thead>
                        <tbody>
                            {products.map((product) => (
                                <tr
                                    key={product.id}
                                    className="border-t border-slate-200"
                                >
                                    <td className="p-4 font-medium">
                                        {product.name}
                                    </td>
                                    <td className="p-4">
                                        {formatPrice(
                                            product.price,
                                        )}
                                    </td>
                                    <td className="p-4">
                                        {product.stock}
                                    </td>
                                    <td className="p-4">
                                        <Link
                                            href={`/products/${product.id}`}
                                            className="text-blue-700 hover:underline"
                                        >
                                            Lihat
                                        </Link>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </main>
    );
}
