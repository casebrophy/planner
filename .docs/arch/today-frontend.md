# Today System (Frontend)

> One page that answers "what needs me now": events, overdue tasks, tasks due today, tasks due in the next 7 days, open tasks with no date, and a link to the Inbox when something is waiting there. Reads tasks and calendar events straight from their services, refreshed every 60 seconds.

## File Map

- `views/TodayView.vue` — **TodayView** — route `/today`; renders `eventSections` and `taskSections`; opens tasks in the global drawer via `useTaskDrawer`
- `composables/useToday.ts` — **useToday** — loads all open tasks and nearby events with `fetchAllPages`, sorts them into buckets; reloads on poll and when the task drawer closes
- `__tests__/composables/useToday.test.ts`, `__tests__/views/TodayView.test.ts`

## useToday return shape

`{ loading, error, overdueTasks, dueTodayTasks, dueSoonTasks, undatedTasks, todayEvents, upcomingEvents, isEmpty, refresh }`

```
openTasks      = status NOT IN (Done, Dismissed)
overdueTasks   = open, dueDate < start of today
dueTodayTasks  = open, dueDate within today
dueSoonTasks   = open, dueDate within the 7 days after today
undatedTasks   = open, no dueDate
todayEvents    = events that start, end or run through today
upcomingEvents = events that start in the next 7 days
```

Every open task is in at most one bucket. Tasks due more than 7 days out are only on the Tasks page.

## Impact Callouts

### ⚠ Dates on all-day events
All-day events carry a date, not a moment. `eventDay()` in `useToday` and `eventTime()` in `TodayView` read the date part as written. Converting it to local time first moves the event to the wrong day.

### ⚠ Errors
`error` is shown on the page, and "All clear!" is hidden while it is set, so a failed load never looks like an empty day.

## Cross-Domain Dependencies

- `services/taskService.ts`, `services/calendarEventService.ts`, `services/fetchAllPages.ts`
- `stores/inboxStore.ts` — `total` for the Inbox link
- `composables/usePolling.ts`, `composables/useTaskDrawer.ts`
- `components/tasks/TaskCard.vue`

The daily plan UI is not part of this page. It lives in `views/DailyPlanView.vue`, see dailyplan-frontend.md.
