import { Link, router } from '@inertiajs/react';
import type { Loan } from './types';

const labels: Record<Loan['status'], string> = {
    pending: 'Menunggu', approved: 'Disetujui', rejected: 'Ditolak', returned: 'Dikembalikan',
};

export default function Index({ loans }: { loans: Loan[] }) {
    return <main className="mx-auto max-w-5xl px-6 py-12 text-slate-900">
        <div className="mb-8 flex items-center justify-between gap-4">
            <div><h1 className="text-3xl font-bold">Peminjaman barang</h1><p className="mt-1 text-slate-500">Kelola pengajuan peminjaman kantor.</p></div>
            <div className="flex gap-3"><Link href="/login" className="rounded-lg border border-slate-300 px-4 py-2">Login</Link><Link href="/loans/create" className="rounded-lg bg-slate-900 px-4 py-2 text-white">Ajukan pinjaman</Link></div>
        </div>
        <div className="overflow-x-auto rounded-xl border border-slate-200">
            <table className="w-full text-left"><thead className="bg-slate-50 text-sm text-slate-500"><tr><th className="p-4">Barang</th><th className="p-4">Peminjam</th><th className="p-4">Jumlah</th><th className="p-4">Status</th><th className="p-4">Aksi</th></tr></thead>
                <tbody>{loans.map((loan) => <tr key={loan.id} className="border-t border-slate-200"><td className="p-4">{loan.product?.name ?? `#${loan.product_id}`}</td><td className="p-4">{loan.user?.name ?? `#${loan.user_id}`}</td><td className="p-4">{loan.quantity}</td><td className="p-4">{labels[loan.status]}</td><td className="p-4 flex gap-3">{loan.status === 'pending' && <button onClick={() => router.post(`/loans/${loan.id}/approve`)} className="text-green-700 hover:underline">Setujui</button>}{loan.status === 'approved' && <button onClick={() => router.post(`/loans/${loan.id}/return`)} className="text-blue-700 hover:underline">Kembalikan</button>}</td></tr>)}</tbody>
            </table>
        </div>
    </main>;
}
