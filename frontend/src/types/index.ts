export type Role = 'client' | 'engineer' | 'manager' | 'admin'
export type ClientType = 'individual' | 'organization'

export type OrderStatus =
  | 'new'
  | 'formed'
  | 'ready'
  | 'completed'

export type PaymentStatus = 'unpaid' | 'partially_paid' | 'paid' | 'partial_refunded' | 'refunded'

export type PaymentMethod = 'cash'

export type FulfillmentType = 'pickup' | 'remote' | 'delivery'

export interface User {
  id: string
  role: Role
  client_type?: ClientType
  organization_name?: string
  inn?: string
  last_name: string
  first_name: string
  middle_name: string
  email: string
  phone?: string
  is_active: boolean
  sections?: string[]
  created_at: string
  competencies?: TaskType[]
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

export type ServiceOptionType = 'select' | 'text' | 'number' | 'boolean' | 'quantity'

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
  unit?: string
  price_per_unit?: number
  min?: number
  max?: number
  step?: number
}

/** Выбранная опция в позиции заказа (order_items.options, JSONB). */
export interface SelectedOption {
  key: string
  label: string
  value: string
  value_label?: string
  price_delta?: number
  unit?: string
  price_per_unit?: number
}

export interface Service {
  id: string
  slug: string
  name: string
  description: string
  technical_doc_url: string
  external_id: string
  base_price: number
  without_price: boolean
  currency: string
  is_active: boolean
  sort_order: number
  options: ServiceOption[]
}

export interface OrderParticipant {
  id: string
  client_type?: ClientType
  organization_name?: string
  inn?: string
  last_name: string
  first_name: string
  middle_name: string
  phone?: string
}

export interface OrderStatusHistory {
  id: number
  status: OrderStatus
  status_code?: number
  event_type?: string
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
  comment: string
  unit_price: number
  total_price: number
  initial_unit_price: number
  price_adjustment_comment: string
  price_adjusted_at?: string | null
  work_done: string
  completed_at: string | null
  position: number
}

export interface OrderEquipment {
  id: string
  name: string
  model: string
  barcode: string
  serial_number: string
  comment: string
  type_id?: number | null
  type?: EquipmentType | null
  created_at: string
  updated_at: string
}

export interface OrderProduct {
  id: string
  product_id?: string | null
  product?: Product | null
  equipment_id?: number | null
  equipment?: EquipmentItem | null
  equipment_issued_at?: string | null
  product_name: string
  quantity: number
  unit: string
  unit_price: number
  total_price: number
  created_by?: string | null
  created_at: string
  updated_at: string
}

export type TaskStatus =
  | 'created'
  | 'postponed'
  | 'returned'
  | 'in_progress'
  | 'done'
  | 'refused'

export interface TaskEquipment {
  id: string
  task_id: string
  client_equipment_id?: number | null
  equipment_name: string
  equipment_barcode: string
}

export interface TaskServiceItem {
  id: string
  task_id: string
  task_type_service_id?: string | null
  service_group_id?: string | null
  service_group_code?: string
  service_id: string
  service_name: string
  options?: SelectedOption[]
  quantity: number
  unit_price?: number
  total_price?: number
}

export interface TaskProductItem {
  id: string
  task_id: string
  task_type_product_id?: string | null
  product_type_id?: number | null
  product_type?: EquipmentType | null
  product_id: string
  product_name: string
  quantity: number
  unit: string
  unit_price?: number
  total_price?: number
}

export type ReturnTargetType = 'task' | 'product'

export interface OrderReturn {
  id: string
  order_id: string
  target_type: ReturnTargetType
  task_id?: string | null
  order_product_id?: string | null
  reason: string
  final: boolean
  amount: number
  created_by_id?: string | null
  created_at: string
  updated_at: string
}

export interface OrderTask {
  id: string
  order_id?: string
  external_id?: string
  external_number?: string
  external_status_code?: number
  client_name?: string
  client_phone?: string
  master?: string
  task_type_id?: string | null
  task_type_name: string
  engineer_id?: string | null
  engineer?: OrderParticipant | null
  status: TaskStatus
  client_comment: string
  work_done: string
  postpone_reason: string
  returns?: OrderReturn[]
  due_date?: string | null
  completed_at?: string | null
  work_started_at?: string | null
  work_stopped_at?: string | null
  work_paused_seconds?: number
  refill_started_at?: string | null
  refill_finished_at?: string | null
  attributes?: Record<string, unknown>
  equipment: TaskEquipment[]
  services: TaskServiceItem[]
  products: TaskProductItem[]
  created_at: string
  updated_at: string
  order_status?: OrderStatus
  order_payment_status?: PaymentStatus
  order_is_asap?: boolean
}

export type TaskScanAction =
  | 'task_started'
  | 'task_completed'
  | 'refill_started'
  | 'refill_finished'
  | 'product_added'
  | 'product_removed'

export interface TaskScanResult {
  task: OrderTask
  action: TaskScanAction
  message: string
}

export interface TaskHistoryItem {
  id: string
  type: string
  message: string
  actor_name?: string
  created_at: string
}

export interface Attachment {
  id: string
  order_id?: string
  task_id?: string
  file_name: string
  content_type: string
  size: number
  uploaded_by_id?: string | null
  uploaded_by_name: string
  url?: string
  created_at: string
}

export interface Order {
  id: string
  external_id?: string
  number?: string
  master?: string
  external_status_code?: number
  public_token: string
  public_url?: string
  status: OrderStatus
  status_code?: number

  items: OrderItem[]
  tasks?: OrderTask[]
  products?: OrderProduct[]
  returns?: OrderReturn[]
  payments?: OrderPaymentOperation[]
  extra_charges?: OrderExtraCharge[]
  equipment: OrderEquipment[]

  client?: OrderParticipant | null
  engineer_id?: string | null
  engineer?: OrderParticipant | null
  manager?: OrderParticipant | null
  purchased_equipment?: ClientEquipment[]

  contact_name: string
  contact_phone: string
  fulfillment_type: FulfillmentType
  address: string
  comment: string
  is_asap: boolean
  work_start_date: string | null
  due_date: string | null

  status_history: OrderStatusHistory[]

  payment_method: PaymentMethod
  payment_status: PaymentStatus
  total_price: number
  paid_amount: number
  refunded_amount: number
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

export interface PublicOrderTask {
  id: string
  task_type_name: string
  status: TaskStatus
  service_names: string[]
  equipment_names: string[]
  total_price: number
}

/** Ограниченное представление заказа для публичной ссылки. */
export interface PublicOrder {
  id: string
  status: OrderStatus
  status_code?: number
  items: PublicOrderItem[]
  tasks: PublicOrderTask[]
  manager_phone: string | null
  fulfillment_type: FulfillmentType
  address: string
  due_date: string | null
  total_price: number
  currency: string
  payment_status: PaymentStatus
  paid_amount: number
  refunded_amount: number
  payments: OrderPaymentOperation[]
  status_history: OrderStatusHistory[]
  created_at: string
}

/** Значения опций: ключ опции → выбранное значение. */
export type OrderOptionValues = Record<string, string>

export interface CreateOrderItemPayload {
  service_id: string
  cartridge_id?: string
  comment?: string
  options?: OrderOptionValues
  quantity: number
}

export interface OrderEquipmentPayload {
  name: string
  model?: string
  barcode: string
  serial_number?: string
  comment?: string
  type_id?: number | null
}

export interface CreateOrderProductPayload {
  product_id?: string
  equipment_id?: number
  quantity: number
}

export interface CreateOrderPayload {
  draft?: boolean
  draft_id?: string
  items?: CreateOrderItemPayload[]
  tasks?: OrderTaskPayload[]
  products?: CreateOrderProductPayload[]
  equipment?: OrderEquipmentPayload[]
  client_id?: string
  engineer_id?: string | null
  contact_name: string
  contact_phone: string
  fulfillment_type: FulfillmentType
  address?: string
  comment?: string
  is_asap?: boolean
  work_start_date?: string | null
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
  work_start_date?: string | null
  clear_work_start_date?: boolean
  due_date?: string | null
  clear_due_date?: boolean
}

export interface OrderListParams {
  status?: OrderStatus
  client_id?: string
  engineer_id?: string
  service_id?: string
  is_asap?: boolean
  search?: string
  date_from?: string
  date_to?: string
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

/** Общие параметры постраничных справочников: поиск, страница и размер страницы. */
export interface PagedSearchParams {
  search?: string
  page?: number
  limit?: number
}

export type EquipmentDataType = 'text' | 'int' | 'number' | 'date' | 'bool'
export type EquipmentFieldScope = 'equipment' | 'product' | 'both'

export interface EquipmentFieldOption {
  id: number
  field_id: number
  parent_id?: number | null
  value: string
  label: string
  sort_order: number
  is_active: boolean
  meta: Record<string, unknown>
}

export interface EquipmentTypeField {
  id: number
  type_id: number
  field_key: string
  label: string
  data_type: EquipmentDataType
  scope: EquipmentFieldScope
  options_kind: string
  required: boolean
  allow_custom: boolean
  sort_order: number
  is_active: boolean
  depends_on_field_id?: number | null
  options: EquipmentFieldOption[]
}

export interface EquipmentType {
  id: number
  code: string
  name: string
  description: string
  external_id: string
  fields?: EquipmentTypeField[]
  created_at: string
}

export interface DictionaryKind {
  id: number
  slug: string
  name: string
  description: string
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface DictionaryItem {
  id: number
  kind_id: number
  parent_id?: number | null
  value: string
  label: string
  sort_order: number
  is_active: boolean
  meta: Record<string, unknown>
  created_at: string
  updated_at: string
}

export interface EquipmentItem {
  id: number
  type_id: number
  type?: EquipmentType
  name: string
  barcode?: string | null
  owner_type: 'client' | 'company'
  sale_price: number
  attributes: Record<string, unknown>
  created_at: string
  updated_at: string
}

export interface EquipmentExemplar {
  id: number
  type_id: number
  name: string
  attributes: Record<string, unknown>
  created_at: string
  updated_at: string
}

export interface EquipmentWritePayload {
  type_id: number
  name?: string
  barcode?: string
  owner_type?: 'client' | 'company'
  sale_price?: number
  attributes: Record<string, unknown>
}

export interface ClientEquipment {
  id: number
  name: string
  barcode: string
  equipment_id: number
  equipment?: EquipmentItem
  client_id?: string | null
  client?: User | null
  client_name: string
  client_phone: string
  created_at: string
  updated_at: string
}

export interface CashRegisterModel {
  id: number
  name: string
  manufacturer: string
  manufacturer_inn: string
  version: string
  is_active: boolean
  excluded_at: string | null
  excluded_reason: string
  created_at: string
  updated_at: string
}

export type ProductType = EquipmentType

export interface TaskTypeEquipment {
  id: string
  task_type_id: string
  equipment_type_id: number
  equipment_type?: { id: number; code: string; name: string }
  min_quantity: number
  max_quantity: number
  sort_order: number
}

export interface TaskTypeServiceGroup {
  id: string
  task_type_id: string
  code: string
  name: string
  min_select: number
  max_select: number
  sort_order: number
}

export interface TaskTypeService {
  id: string
  task_type_id: string
  group_id?: string | null
  service_id: string
  service?: Service
  quantity: number
  is_default: boolean
  sort_order: number
}

export interface TaskTypeProduct {
  id: string
  task_type_id: string
  product_type_id: number
  product_type?: ProductType
  product_id?: string | null
  product?: Product | null
  quantity: number
  required: boolean
  sort_order: number
}

export type TaskFieldDataType =
  | 'text'
  | 'select'
  | 'bool'
  | 'number'
  | 'date'
  | 'cash_register_model'
  | 'phone'

export interface TaskTypeFieldOption {
  id: string
  field_id: string
  value: string
  label: string
  sort_order: number
  is_active: boolean
  created_at: string
}

export interface TaskTypeField {
  id: string
  task_type_id: string
  field_key: string
  label: string
  data_type: TaskFieldDataType
  required: boolean
  sort_order: number
  is_active: boolean
  options: TaskTypeFieldOption[]
  created_at: string
  updated_at: string
}

export interface TaskType {
  id: string
  code: string
  name: string
  description: string
  is_active: boolean
  equipment: TaskTypeEquipment[]
  service_groups: TaskTypeServiceGroup[]
  services: TaskTypeService[]
  products: TaskTypeProduct[]
  fields: TaskTypeField[]
  created_at: string
  updated_at: string
}

export interface OrderTaskServiceSelection {
  task_type_service_id?: string
  service_id: string
  quantity?: number
  options?: Record<string, string>
}

export interface OrderTaskProductSelection {
  task_type_product_id: string
  product_id: string
  quantity?: number
}

export type PaymentOperationKind = 'payment' | 'refund'

export interface OrderPaymentOperation {
  id: string
  order_id: string
  kind: PaymentOperationKind
  amount: number
  method: 'cash' | 'card' | 'transfer'
  comment: string
  created_by_id?: string | null
  created_by?: OrderParticipant | null
  created_at: string
}

export interface OrderExtraCharge {
  id: string
  order_id: string
  amount: number
  comment: string
  created_by_id?: string | null
  created_by?: OrderParticipant | null
  created_at: string
}

export interface OrderTaskPayload {
  task_type_id: string
  engineer_id?: string | null
  equipment_ids: number[]
  service_selections: OrderTaskServiceSelection[]
  product_selections: OrderTaskProductSelection[]
  comment?: string
  due_date?: string | null
  attributes?: Record<string, unknown>
}

export interface Product {
  id: string
  barcode: string
  name: string
  price: number
  unit: string
  manufacturer: string | null
  external_id: string
  external_barcode: string
  attributes: Record<string, unknown>
  product_type_id?: number | null
  product_type?: ProductType | null
  created_at: string
  updated_at: string
}

export interface NomenclatureImportResult {
  products: number
  services: number
  types: number
  skipped: number
}

/** Действие обслуживания картриджа из справочника /actions. */
export interface MaintenanceAction {
  id: string
  name: string
  barcode: string
  price: number
  created_at: string
  updated_at: string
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
