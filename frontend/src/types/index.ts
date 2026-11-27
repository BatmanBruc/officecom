export type Role = 'client' | 'engineer' | 'manager' | 'admin'

export type OrderStatus = 'new' | 'in_progress' | 'completed' | 'canceled'

export type PaymentStatus = 'unpaid' | 'paid' | 'refunded'

export type PaymentMethod = 'cash' | 'online'

export type FulfillmentType = 'pickup' | 'remote' | 'delivery'

export interface User {
  id: string
  role: Role
  last_name: string
  first_name: string
  middle_name: string
  email: string
  phone?: string
  is_active: boolean
  created_at: string
  competencies?: Service[]
}

export interface AuthSession {
  access_token: string
  refresh_token: string
  expires_in: number
  user: User
}

export interface LoginPayload {
  email: string
  password: string
}

export interface RegisterPayload {
  last_name: string
  first_name: string
  middle_name: string
  email: string
  phone: string
  password: string
}

export type ServiceOptionType = 'select' | 'text' | 'number' | 'boolean'

export interface ServiceOptionChoice {
  value: string
  label: string
  price_delta?: number
}

/** Описание опции услуги (services.options, JSONB). */
export interface ServiceOption {
  key: string
  label: string
  type: ServiceOptionType
  required: boolean
  placeholder?: string
  choices?: ServiceOptionChoice[]
}

/** Выбранная опция в позиции заказа (order_items.options, JSONB). */
export interface SelectedOption {
  key: string
  label: string
  value: string
  value_label?: string
  price_delta?: number
}

export interface Service {
  id: string
  slug: string
  name: string
  description: string
  technical_doc_url: string
  base_price: number
  currency: string
  is_active: boolean
  sort_order: number
  options: ServiceOption[]
}

export interface OrderParticipant {
  id: string
  last_name: string
  first_name: string
  middle_name: string
  phone?: string
}

export interface OrderStatusHistory {
  id: number
  status: OrderStatus
  comment: string
  changed_by?: OrderParticipant | null
  created_at: string
}

export interface OrderItem {
  id: string
  service_id: string
  service?: Service | null
  service_name: string
  technical_doc_url: string
  options: SelectedOption[]
  quantity: number
  unit_price: number
  total_price: number
  work_done: string
  completed_at: string | null
  position: number
}

export interface Order {
  id: string
  public_token: string
  public_url?: string
  status: OrderStatus

  items: OrderItem[]

  client?: OrderParticipant | null
  engineer?: OrderParticipant | null
  manager?: OrderParticipant | null

  contact_name: string
  contact_phone: string
  fulfillment_type: FulfillmentType
  address: string
  comment: string
  is_asap: boolean
  due_date: string | null

  status_history: OrderStatusHistory[]

  payment_method: PaymentMethod
  payment_status: PaymentStatus
  total_price: number
  currency: string
  paid_at: string | null

  created_at: string
  updated_at: string
}

/** Позиция в публичном представлении заказа. */
export interface PublicOrderItem {
  id: string
  service_name: string
  technical_doc_url: string
  options: SelectedOption[]
  quantity: number
  unit_price: number
  total_price: number
}

/** Ограниченное представление заказа для публичной ссылки. */
export interface PublicOrder {
  id: string
  status: OrderStatus
  items: PublicOrderItem[]
  manager_phone: string | null
  fulfillment_type: FulfillmentType
  address: string
  due_date: string | null
  total_price: number
  currency: string
  payment_status: PaymentStatus
  status_history: OrderStatusHistory[]
  created_at: string
}

/** Значения опций: ключ опции → выбранное значение. */
export type OrderOptionValues = Record<string, string>

export interface CreateOrderItemPayload {
  service_id: string
  options?: OrderOptionValues
  quantity: number
}

export interface CreateOrderPayload {
  items: CreateOrderItemPayload[]
  client_id?: string
  engineer_id?: string | null
  contact_name: string
  contact_phone: string
  fulfillment_type: FulfillmentType
  address?: string
  comment?: string
  is_asap?: boolean
  due_date?: string | null
  payment_method: PaymentMethod
}

export type UpdateOrderPayload = Partial<CreateOrderPayload> & {
  contact_name?: string
  contact_phone?: string
  fulfillment_type?: FulfillmentType
  address?: string
  comment?: string
  is_asap?: boolean
  due_date?: string | null
}

export interface OrderListParams {
  status?: OrderStatus
  client_id?: string
  engineer_id?: string
  service_id?: string
  is_asap?: boolean
  page?: number
  limit?: number
}

export interface AssignOrderPayload {
  engineer_id: string
}

export interface CompleteOrderPayload {
  comment?: string
}

export interface CancelOrderPayload {
  comment?: string
}

export interface Paginated<T> {
  items: T[]
  total: number
  page: number
  limit: number
}

export interface ApiErrorPayload {
  error: {
    code: string
    message: string
    details?: Record<string, string>
  }
  request_id?: string
}
