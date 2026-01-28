'use client';

import { useEffect, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import { CheckCircle, XCircle, Loader2 } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import Link from 'next/link';

export default function SuccessPage() {
  const searchParams = useSearchParams();
  const [status, setStatus] = useState<'loading' | 'success' | 'failed'>('loading');
  const orderId = searchParams.get('order_id');
  const statusCode = searchParams.get('status_code');
  const transactionStatus = searchParams.get('transaction_status');

  useEffect(() => {
    // Simulasi verifikasi status pembayaran
    setTimeout(() => {
      if (transactionStatus === 'settlement' || transactionStatus === 'capture') {
        setStatus('success');
      } else {
        setStatus('failed');
      }
    }, 1500);
  }, [transactionStatus]);

  return (
    <div className="min-h-screen bg-gradient-to-br from-green-50 via-white to-emerald-50 flex items-center justify-center py-12 px-4">
      <Card className="max-w-md w-full">
        <CardHeader>
          <CardTitle className="text-center">
            {status === 'loading' && 'Memverifikasi Pembayaran...'}
            {status === 'success' && 'Pembayaran Berhasil!'}
            {status === 'failed' && 'Pembayaran Gagal'}
          </CardTitle>
        </CardHeader>
        <CardContent className="text-center">
          {status === 'loading' && (
            <div className="py-8">
              <Loader2 className="w-16 h-16 mx-auto text-primary animate-spin" />
              <p className="mt-4 text-gray-600">Mohon tunggu sebentar...</p>
            </div>
          )}

          {status === 'success' && (
            <div className="py-8">
              <CheckCircle className="w-16 h-16 mx-auto text-green-500 mb-4" />
              <h3 className="text-xl font-semibold text-gray-900 mb-2">
                Reservasi Dikonfirmasi!
              </h3>
              <p className="text-gray-600 mb-6">
                Pembayaran Anda telah berhasil diproses. Kami telah mengirimkan email konfirmasi ke alamat Anda.
              </p>
              {orderId && (
                <div className="bg-gray-50 p-4 rounded-lg mb-6">
                  <p className="text-sm text-gray-600">ID Pesanan</p>
                  <p className="font-mono font-semibold text-gray-900">{orderId}</p>
                </div>
              )}
              <Link href="/">
                <Button className="w-full">Kembali ke Beranda</Button>
              </Link>
            </div>
          )}

          {status === 'failed' && (
            <div className="py-8">
              <XCircle className="w-16 h-16 mx-auto text-red-500 mb-4" />
              <h3 className="text-xl font-semibold text-gray-900 mb-2">
                Pembayaran Tidak Berhasil
              </h3>
              <p className="text-gray-600 mb-6">
                Maaf, pembayaran Anda tidak dapat diproses. Silakan coba lagi.
              </p>
              <Link href="/">
                <Button className="w-full">Coba Lagi</Button>
              </Link>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}