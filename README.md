## Planned Rules

### Context Propagation

- [ ] Detect lost context propagation
- [ ] Detect `context.Background()` replacing parent context
- [ ] Detect `context.TODO()` in production code
- [ ] Ensure request context is propagated across service boundaries

### Context Cancellation

- [ ] Detect missing `cancel()` calls
- [ ] Detect goroutines that ignore context cancellation
- [ ] Detect contexts that outlive their parent request

### Context Deadlines

- [ ] Detect HTTP requests without context deadlines
- [ ] Detect database queries without context deadlines
- [ ] Validate timeout hierarchy between parent and child contexts

### Context Values

- [ ] Detect string keys in `context.WithValue`
- [ ] Enforce typed context keys
- [ ] Detect large objects stored in context
- [ ] Detect sensitive values (passwords, tokens, secrets) stored in context
- [ ] Detect duplicate context keys
- [ ] Warn when business data is stored in context instead of function parameters

### Service Boundaries

- [ ] Ensure incoming request context is passed to service methods
- [ ] Ensure service context is propagated to repository methods
- [ ] Ensure repository context is propagated to database calls
- [ ] Ensure context is propagated to HTTP/gRPC/Kafka clients
- [ ] Detect creation of a new root context inside service layers

### Observability

- [ ] Ensure Trace ID is propagated
- [ ] Ensure Request ID is propagated
- [ ] Detect logger calls without context
- [ ] Detect OpenTelemetry spans without proper context
