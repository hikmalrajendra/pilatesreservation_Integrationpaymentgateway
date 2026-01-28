import axios from 'axios';
import {
  AvailabilityResponse,
  CourtsResponse,
  CreateReservationRequest,
  CreateReservationResponse,
  Reservation,
} from '@/types';

const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

const apiClient = axios.create({
  baseURL: `${API_URL}/api`,
  headers: {
    'Content-Type': 'application/json',
  },
});

export const reservationAPI = {
  // Get available time slots for a specific date
  getAvailability: async (date: string): Promise<AvailabilityResponse> => {
    const response = await apiClient.get(`/availability?date=${date}`);
    return response.data;
  },

  // Get available courts for a specific date and time slot
  getCourts: async (date: string, timeSlot: string): Promise<CourtsResponse> => {
    const response = await apiClient.get(
      `/courts?date=${date}&time_slot=${encodeURIComponent(timeSlot)}`
    );
    return response.data;
  },

  // Create a new reservation
  createReservation: async (
    data: CreateReservationRequest
  ): Promise<CreateReservationResponse> => {
    const response = await apiClient.post('/reservations', data);
    return response.data;
  },

  // Get reservation by ID
  getReservation: async (id: number): Promise<Reservation> => {
    const response = await apiClient.get(`/reservations/${id}`);
    return response.data;
  },

  // Update payment status (callback from payment gateway)
  updatePaymentStatus: async (
    reservationId: number,
    status: string
  ): Promise<void> => {
    await apiClient.post(`/reservations/${reservationId}/payment`, { status });
  },
};

export default apiClient;