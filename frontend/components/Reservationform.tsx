'use client';

import { useState, useEffect } from 'react';
import { format, addDays } from 'date-fns';
import { id } from 'date-fns/locale';
import { Calendar, Clock, MapPin, User, Mail, Phone, CreditCard } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { reservationAPI } from '@/lib/api';
import { formatCurrency, formatDate } from '@/lib/utils';
import { TimeSlot, Court } from '@/types';
import toast from 'react-hot-toast';

export default function ReservationForm() {
  const [step, setStep] = useState(1);
  const [selectedDate, setSelectedDate] = useState('');
  const [selectedTimeSlot, setSelectedTimeSlot] = useState('');
  const [selectedCourt, setSelectedCourt] = useState<number | null>(null);
  const [timeSlots, setTimeSlots] = useState<TimeSlot[]>([]);
  const [courts, setCourts] = useState<Court[]>([]);
  const [loading, setLoading] = useState(false);
  
  const [formData, setFormData] = useState({
    name: '',
    email: '',
    phone: '',
  });

  const PRICE_PER_SESSION = 150000;

  // Generate next 14 days
  const availableDates = Array.from({ length: 14 }, (_, i) => {
    const date = addDays(new Date(), i);
    return format(date, 'yyyy-MM-dd');
  });

  // Fetch slot waktu ketika tanggal booking di[ilih]
  useEffect(() => {
    if (selectedDate) {
      fetchTimeSlots();
    }
  }, [selectedDate]);

  // Fetch courts ketika waktu dipilih
  useEffect(() => {
    if (selectedDate && selectedTimeSlot) {
      fetchCourts();
    }
  }, [selectedDate, selectedTimeSlot]);

  const fetchTimeSlots = async () => {
    setLoading(true);
    try {
      const data = await reservationAPI.getAvailability(selectedDate);
      setTimeSlots(data.time_slots);
    } catch (error) {
      toast.error('Gagal memuat jadwal tersedia');
      console.error(error);
    } finally {
      setLoading(false);
    }
  };

  const fetchCourts = async () => {
    setLoading(true);
    try {
      const data = await reservationAPI.getCourts(selectedDate, selectedTimeSlot);
      setCourts(data.courts);
    } catch (error) {
      toast.error('Gagal memuat court tersedia');
      console.error(error);
    } finally {
      setLoading(false);
    }
  };

  const handleDateSelect = (date: string) => {
    setSelectedDate(date);
    setSelectedTimeSlot('');
    setSelectedCourt(null);
    setStep(2);
  };

  const handleTimeSlotSelect = (timeSlot: string) => {
    setSelectedTimeSlot(timeSlot);
    setSelectedCourt(null);
    setStep(3);
  };

  const handleCourtSelect = (courtId: number) => {
    setSelectedCourt(courtId);
    setStep(4);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!selectedDate || !selectedTimeSlot || !selectedCourt) {
      toast.error('Silakan lengkapi semua pilihan');
      return;
    }

    setLoading(true);
    try {
      const response = await reservationAPI.createReservation({
        date: selectedDate,
        time_slot: selectedTimeSlot,
        court_id: selectedCourt,
        customer_name: formData.name,
        customer_email: formData.email,
        customer_phone: formData.phone,
        total_amount: PRICE_PER_SESSION,
      });

      toast.success('Reservasi berhasil dibuat!');
      
      // Redirect to payment
      if (response.payment_url) {
        window.location.href = response.payment_url;
      }
    } catch (error: any) {
      toast.error(error.response?.data?.error || 'Gagal membuat reservasi');
      console.error(error);
    } finally {
      setLoading(false);
    }
  };

  const handleBack = () => {
    if (step > 1) {
      setStep(step - 1);
      if (step === 2) {
        setSelectedDate('');
        setSelectedTimeSlot('');
        setSelectedCourt(null);
      } else if (step === 3) {
        setSelectedTimeSlot('');
        setSelectedCourt(null);
      } else if (step === 4) {
        setSelectedCourt(null);
      }
    }
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-green-50 via-white to-emerald-50 py-12 px-4">
      <div className="max-w-4xl mx-auto">
        {/* Header */}
        <div className="text-center mb-8">
          <h1 className="text-4xl font-bold text-gray-900 mb-2">Bamal Pilates Studio</h1>
          <p className="text-gray-600">Reservasi Sesi Pilates Anda</p>
        </div>

        {/* Progress Steps */}
        <div className="mb-8">
          <div className="flex items-center justify-center max-w-3xl mx-auto">
            {[
              { num: 1, label: 'Pilih Tanggal' },
              { num: 2, label: 'Pilih Waktu' },
              { num: 3, label: 'Pilih Court' },
              { num: 4, label: 'Detail' },
            ].map((item, index) => (
              <div key={item.num} className="flex items-center">
                <div className="flex flex-col items-center">
                  <div
                    className={`w-10 h-10 rounded-full flex items-center justify-center font-semibold ${
                      item.num <= step
                        ? 'bg-primary text-white'
                        : 'bg-gray-200 text-gray-500'
                    }`}
                  >
                    {item.num}
                  </div>
                  <span className="text-xs text-gray-600 mt-2 whitespace-nowrap">
                    {item.label}
                  </span>
                </div>
                {index < 3 && (
                  <div
                    className={`w-24 md:w-32 h-1 mx-2 mb-6 ${
                      item.num < step ? 'bg-primary' : 'bg-gray-200'
                    }`}
                  />
                )}
              </div>
            ))}
          </div>
        </div>

        {/* Step 1: Select Date */}
        {step >= 1 && (
          <Card className="mb-6">
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Calendar className="w-5 h-5" />
                Pilih Tanggal
              </CardTitle>
              <CardDescription>Pilih tanggal untuk sesi Pilates Anda</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
                {availableDates.map((date) => (
                  <button
                    key={date}
                    onClick={() => handleDateSelect(date)}
                    disabled={step > 1 && selectedDate !== date}
                    className={`p-4 rounded-lg border-2 transition-all ${
                      selectedDate === date
                        ? 'border-primary bg-primary/10 shadow-md'
                        : 'border-gray-200 hover:border-primary/50 hover:shadow'
                    } ${step > 1 && selectedDate !== date ? 'opacity-50' : ''}`}
                  >
                    <div className="text-sm font-semibold text-gray-900">
                      {format(new Date(date), 'EEE', { locale: id })}
                    </div>
                    <div className="text-2xl font-bold text-gray-900">
                      {format(new Date(date), 'd')}
                    </div>
                    <div className="text-xs text-gray-600">
                      {format(new Date(date), 'MMM yyyy', { locale: id })}
                    </div>
                  </button>
                ))}
              </div>
            </CardContent>
          </Card>
        )}

        {/* Step 2: Select Time Slot */}
        {step >= 2 && selectedDate && (
          <Card className="mb-6">
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Clock className="w-5 h-5" />
                Pilih Waktu
              </CardTitle>
              <CardDescription>
                Waktu tersedia untuk {formatDate(selectedDate)}
              </CardDescription>
            </CardHeader>
            <CardContent>
              {loading ? (
                <div className="text-center py-8">Loading...</div>
              ) : (
                <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
                  {timeSlots.map((slot) => (
                    <button
                      key={slot.time}
                      onClick={() => handleTimeSlotSelect(slot.time)}
                      disabled={!slot.is_available || (step > 2 && selectedTimeSlot !== slot.time)}
                      className={`p-4 rounded-lg border-2 transition-all ${
                        selectedTimeSlot === slot.time
                          ? 'border-primary bg-primary/10 shadow-md'
                          : slot.is_available
                          ? 'border-gray-200 hover:border-primary/50 hover:shadow'
                          : 'border-gray-200 bg-gray-100 cursor-not-allowed'
                      } ${step > 2 && selectedTimeSlot !== slot.time ? 'opacity-50' : ''}`}
                    >
                      <div className="text-lg font-bold text-gray-900">{slot.time}</div>
                      <div className="text-xs text-gray-600">
                        {slot.is_available
                          ? `${slot.available_courts} court tersedia`
                          : 'Penuh'}
                      </div>
                    </button>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        )}

        {/* Step 3: Select Court */}
        {step >= 3 && selectedTimeSlot && (
          <Card className="mb-6">
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <MapPin className="w-5 h-5" />
                Pilih Court
              </CardTitle>
              <CardDescription>Court tersedia untuk sesi Anda</CardDescription>
            </CardHeader>
            <CardContent>
              {loading ? (
                <div className="text-center py-8">Loading...</div>
              ) : (
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  {courts.map((court) => (
                    <button
                      key={court.id}
                      onClick={() => handleCourtSelect(court.id)}
                      disabled={!court.is_available || (step > 3 && selectedCourt !== court.id)}
                      className={`p-6 rounded-lg border-2 transition-all text-left ${
                        selectedCourt === court.id
                          ? 'border-primary bg-primary/10 shadow-md'
                          : court.is_available
                          ? 'border-gray-200 hover:border-primary/50 hover:shadow'
                          : 'border-gray-200 bg-gray-100 cursor-not-allowed'
                      } ${step > 3 && selectedCourt !== court.id ? 'opacity-50' : ''}`}
                    >
                      <div className="text-xl font-bold text-gray-900 mb-2">{court.name}</div>
                      <div className="text-sm text-gray-600">
                        Kapasitas: {court.capacity} orang
                      </div>
                      <div className="mt-2">
                        {court.is_available ? (
                          <span className="text-xs bg-green-100 text-green-800 px-2 py-1 rounded">
                            Tersedia
                          </span>
                        ) : (
                          <span className="text-xs bg-gray-200 text-gray-600 px-2 py-1 rounded">
                            Tidak Tersedia
                          </span>
                        )}
                      </div>
                    </button>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        )}

        {/* Step 4: Customer Details */}
        {step >= 4 && selectedCourt && (
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <User className="w-5 h-5" />
                Detail Pelanggan
              </CardTitle>
              <CardDescription>Masukkan informasi Anda</CardDescription>
            </CardHeader>
            <CardContent>
              <form onSubmit={handleSubmit} className="space-y-4">
                <div className="space-y-2">
                  <Label htmlFor="name">Nama Lengkap</Label>
                  <div className="relative">
                    <User className="absolute left-3 top-3 h-4 w-4 text-gray-400" />
                    <Input
                      id="name"
                      type="text"
                      placeholder="John Doe"
                      value={formData.name}
                      onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                      required
                      className="pl-10"
                    />
                  </div>
                </div>

                <div className="space-y-2">
                  <Label htmlFor="email">Email</Label>
                  <div className="relative">
                    <Mail className="absolute left-3 top-3 h-4 w-4 text-gray-400" />
                    <Input
                      id="email"
                      type="email"
                      placeholder="john@example.com"
                      value={formData.email}
                      onChange={(e) => setFormData({ ...formData, email: e.target.value })}
                      required
                      className="pl-10"
                    />
                  </div>
                </div>

                <div className="space-y-2">
                  <Label htmlFor="phone">Nomor Telepon</Label>
                  <div className="relative">
                    <Phone className="absolute left-3 top-3 h-4 w-4 text-gray-400" />
                    <Input
                      id="phone"
                      type="tel"
                      placeholder="08123456789"
                      value={formData.phone}
                      onChange={(e) => setFormData({ ...formData, phone: e.target.value })}
                      required
                      className="pl-10"
                    />
                  </div>
                </div>

                {/* Summary */}
                <div className="bg-gray-50 p-4 rounded-lg space-y-2 mt-6">
                  <h3 className="font-semibold text-gray-900 mb-3">Ringkasan Reservasi</h3>
                  <div className="flex justify-between text-sm">
                    <span className="text-gray-600">Tanggal:</span>
                    <span className="font-medium">{formatDate(selectedDate)}</span>
                  </div>
                  <div className="flex justify-between text-sm">
                    <span className="text-gray-600">Waktu:</span>
                    <span className="font-medium">{selectedTimeSlot}</span>
                  </div>
                  <div className="flex justify-between text-sm">
                    <span className="text-gray-600">Court:</span>
                    <span className="font-medium">
                      {courts.find((c) => c.id === selectedCourt)?.name}
                    </span>
                  </div>
                  <div className="border-t pt-2 mt-2">
                    <div className="flex justify-between">
                      <span className="font-semibold text-gray-900">Total:</span>
                      <span className="font-bold text-primary text-lg">
                        {formatCurrency(PRICE_PER_SESSION)}
                      </span>
                    </div>
                  </div>
                </div>

                {/* Action Buttons */}
                <div className="flex gap-3 mt-6">
                  <Button
                    type="button"
                    variant="outline"
                    onClick={handleBack}
                    className="flex-1"
                  >
                    Kembali
                  </Button>
                  <Button
                    type="submit"
                    disabled={loading}
                    className="flex-1 bg-primary hover:bg-primary/90"
                  >
                    <CreditCard className="w-4 h-4 mr-2" />
                    {loading ? 'Memproses...' : 'Lanjut ke Pembayaran'}
                  </Button>
                </div>
              </form>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  );
}