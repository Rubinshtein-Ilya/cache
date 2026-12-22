## Установка

```bash
go get -u github.com/Rubinshtein-Ilya/cache
```

## Использование

```go
package main

import (
	"fmt"
	"time"

	"github.com/Rubinshtein-Ilya/cache"
)

func main() {
	c := cache.New()
	defer c.Close()

	c.Set("userId", 42, 5*time.Second)
	fmt.Println(c.Get("userId")) // 42 <nil>

	c.Delete("userId")
	fmt.Println(c.Get("userId")) // <nil> cache: key not found
}
```

## Методы

- `New() *Cache` — создать кеш и запустить фоновую очистку.
- `Set(key string, value any, ttl time.Duration)` — записать значение по ключу на время `ttl`.
- `Get(key string) (any, error)` — получить значение; `ErrNotFound`, если ключа нет или срок истёк.
- `Delete(key string)` — удалить ключ.
- `Close()` — остановить фоновую очистку; вызывать один раз.

Методы `Set`, `Get` и `Delete` безопасны для одновременного вызова из разных горутин.
