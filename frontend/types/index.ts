export interface Court {
  id: number;
  name: string;
  capacity: number;
  is_available: boolean;
}

export interface TimeSlot {
  id: number;
  time: string;
  is_available: boolean;
  available_courts: number;
}

export interface Reservation {
  id?: number;
  date: string;
  time_slot: string;
  court_id: number;
  court_name?: string;
  customer_name: string;
  customer_email: string;
  customer_phone: string;
  status: 'pending' | 'confirmed' | 'cancelled';
  payment_status: 'pending' | 'paid' | 'failed';
  payment_url?: string;
  total_amount: number;
}

export interface AvailabilityResponse {
  date: string;
  time_slots: TimeSlot[];
}

export interface CourtsResponse {
  courts: Court[];
}

export interface CreateReservationRequest {
  date: string;
  time_slot: string;
  court_id: number;
  customer_name: string;
  customer_email: string;
  customer_phone: string;
  total_amount: number;
}

export interface CreateReservationResponse {
  reservation: Reservation;
  payment_url: string;
}