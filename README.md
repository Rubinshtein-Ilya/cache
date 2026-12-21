## Установка

```bash
go get -u github.com/Rubinshtein-Ilya/cache
```

## Использование

```go
package main

import (
	"fmt"

	"github.com/Rubinshtein-Ilya/cache"
)

func main() {
	c := cache.New()

	c.Set("userId", 42)
	fmt.Println(c.Get("userId"))

	c.Delete("userId")
	fmt.Println(c.Get("userId"))
}
```

## Методы

- `New() *Cache` — создать кеш.
- `Set(key string, value interface{})` — записать значение по ключу.
- `Get(key string) interface{}` — получить значение; `nil`, если ключа нет.
- `Delete(key string)` — удалить ключ.
