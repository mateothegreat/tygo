Snake case flavor converts untagged field names to snake_case, tag names are kept as-is

```yaml
flavor: "snake"
```

```go
type Account struct {
    UserID      string
    HTTPServer  string
    CreatedAt   string
    Field2Name  string
    ID          string
    Tagged      string `json:"TaggedName"`
    Ignored     string `json:"-"`
}
```

```ts
export interface Account {
  user_id: string;
  http_server: string;
  created_at: string;
  field2_name: string;
  id: string;
  TaggedName: string;
}
```
