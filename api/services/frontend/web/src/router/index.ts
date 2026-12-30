import { createRouter, createWebHistory } from 'vue-router'

const InboxView = () => import('@/views/InboxView.vue')
const DashboardView = () => import('@/views/DashboardView.vue')
const TaskBoardView = () => import('@/views/TaskBoardView.vue')
const ContextBoardView = () => import('@/views/ContextBoardView.vue')
const ContextDetailView = () => import('@/views/ContextDetailView.vue')
const ClarificationView = () => import('@/views/ClarificationView.vue')
const TodayView = () => import('@/views/TodayView.vue')
const EventsView = () => import('@/views/EventsView.vue')
const SearchView = () => import('@/views/SearchView.vue')
const TransactionBoardView = () => import('@/views/TransactionBoardView.vue')
const DailyPlanView = () => import('@/views/DailyPlanView.vue')
const CalendarView = () => import('@/views/CalendarView.vue')
const NotesBoardView = () => import('@/views/NotesBoardView.vue')
const NoteDetailView = () => import('@/views/NoteDetailView.vue')
const HabitsView = () => import('@/views/HabitsView.vue')
const SettingsView = () => import('@/views/SettingsView.vue')
const RawInputQueueView = () => import('@/views/RawInputQueueView.vue')
const RawInputDetailView = () => import('@/views/RawInputDetailView.vue')
const CaptureView = () => import('@/views/CaptureView.vue')
const ReceiptCaptureView = () => import('@/views/ReceiptCaptureView.vue')

const routes = [
  { path: '/', redirect: '/inbox' },
  { path: '/inbox', name: 'inbox', component: InboxView },
  { path: '/today', name: 'today', component: TodayView },
  { path: '/tasks', name: 'tasks', component: TaskBoardView },
  { path: '/tasks/:id', name: 'task-detail', component: TaskBoardView, props: true },
  {
    path: '/notes',
    name: 'notes',
    component: NotesBoardView,
    children: [{ path: ':id', name: 'note-detail', component: NoteDetailView, props: true }],
  },
  { path: '/search', name: 'search', component: SearchView },

  // Hidden from the navigation, still reachable by address. See config/features.ts.
  { path: '/dashboard', name: 'dashboard', component: DashboardView },
  { path: '/daily-plan', name: 'daily-plan', component: DailyPlanView },
  { path: '/events', name: 'events', component: EventsView },
  { path: '/calendar', name: 'calendar', component: CalendarView },
  { path: '/contexts', name: 'contexts', component: ContextBoardView },
  { path: '/contexts/:id', name: 'context-detail', component: ContextDetailView, props: true },
  { path: '/habits', name: 'habits', component: HabitsView },
  { path: '/transactions', name: 'transactions', component: TransactionBoardView },
  {
    path: '/ingest-queue',
    name: 'ingest-queue',
    component: RawInputQueueView,
    children: [{ path: ':id', name: 'rawinput-detail', component: RawInputDetailView, props: true }],
  },
  { path: '/clarifications', name: 'clarifications', component: ClarificationView },
  { path: '/settings', name: 'settings', component: SettingsView },
  { path: '/capture', name: 'capture', component: CaptureView },
  { path: '/receipts', name: 'receipts', component: ReceiptCaptureView },
]

export const router = createRouter({
  history: createWebHistory(),
  routes,
})
