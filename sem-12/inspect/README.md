# Описание значения

Простая задача. Диагностический журнал получает произвольные значения.
Нужно описать их тип, категорию и наличие nil.

```go
func Describe(value any) Info

type Info struct {
    Type  string
    Kind  reflect.Kind
    IsNil bool
}
```

- Type — строка из reflect.Type.String для конкретного значения.
- Kind — категория reflect.Kind. У собственного типа Age с базовым int
  категория равна reflect.Int.
- IsNil — признак nil для указателей, срезов, карт, каналов, функций и
  интерфейсных значений. Для остальных категорий, включая UnsafePointer,
  верните false.
- Для аргумента nil верните Type == "<nil>", Kind == reflect.Invalid,
  IsNil == true.

Для числа 42 получится {"int", reflect.Int, false}.
Для `var p *int` получится {"*int", reflect.Ptr, true}.
Пустой созданный срез `[]int{}` даст IsNil == false, а
`[]int(nil)` — true. Если nil-указатель положили в any, Describe
по-прежнему должен увидеть его конкретный тип.

Функция ничего не изменяет и работает без panic на любом входе.
Подсказка — сначала IsValid, затем Kind и при подходящей категории IsNil.

```sh
go test -timeout=1m ./inspect
```
