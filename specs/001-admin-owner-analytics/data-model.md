# Data Model: Admin and Owner Analytics

## AnalyticsScope

- `scope_type`: `platform` or `store`
- `scope_id`: optional store identifier when scope is `store`
- `access_role`: `admin` or `store_owner`

### Rules

- Platform scope includes all stores.
- Store scope includes exactly one store.
- Store owners may only access the store they own.
- Administrators may access any store scope.

## AnalyticsPeriod

- `range_key`: preset or custom range label
- `from_date`: start of selected period in UTC
- `to_date`: end boundary in UTC
- `compare_mode`: `previous_period`, `previous_year`, or `none`
- `granularity`: `day`, `week`, or `month`

### Rules

- Date boundaries are treated as UTC half-open intervals.
- `from_date` must be before `to_date`.
- Custom ranges require both boundaries.

## AnalyticsSummary

- `orders`
- `revenue`
- `customers`
- `stores`
- `cancel_rate`

### Rules

- Summary fields must be scoped to the selected analytics boundary.
- Revenue must use a stable money representation.

## AnalyticsChartSeries

- `revenue_orders` time series
- `order_status` breakdown
- `revenue_by_city` platform view only
- `top_menu_items` store view only
- `peak_hours` store view only

### Rules

- Chart outputs must remain separate from summary metrics.
- Chart fields must be serializable without derived business logic on the client.
