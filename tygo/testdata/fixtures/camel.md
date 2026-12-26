Camel case flavor converts untagged field names to camelCase, tag names are kept as-is

```yaml
flavor: "camel"
```

```go
type Account struct {
    UserID      string
    HTTPServer  string
    CreatedAt   string
    Field2Name  string
    ID          string
    Foo_Bar     string
    Tagged      string `json:"TaggedName"`
    Ignored     string `json:"-"`
}
```

```ts
export interface Account {
  userId: string;
  httpServer: string;
  createdAt: string;
  field2Name: string;
  id: string;
  fooBar: string;
  taggedName: string;
}
```
