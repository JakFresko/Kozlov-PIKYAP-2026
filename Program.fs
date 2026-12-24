open System

let sumAndProductTupled (a: int, b: int) = (a + b, a * b)

let sumAndProductCurried (a: int) (b: int) = (a + b, a * b)

let rec sumRange a b =
    if a > b then 0
    else a + sumRange (a + 1) b

let sumRangeTail a b =
    let rec loop acc current =
        if current > b then acc
        else loop (acc + current) (current + 1)
    loop 0 a

let rec stopped commands =
    match commands with
    | [] -> "остановлен"
    | "play" :: rest ->
        printfn "остановлен -> играет"
        playing rest
    | _ :: rest -> stopped rest

and playing commands =
    match commands with
    | [] -> "играет"
    | "pause" :: rest ->
        printfn "играет -> на паузе"
        paused rest
    | "stop" :: rest ->
        printfn "играет -> остановлен"
        stopped rest
    | _ :: rest -> playing rest

and paused commands =
    match commands with
    | [] -> "на паузе"
    | "play" :: rest ->
        printfn "на паузе -> играет"
        playing rest
    | "stop" :: rest ->
        printfn "на паузе -> остановлен"
        stopped rest
    | _ :: rest -> paused rest

let applyTupled (a: int, b: int, c: int) (f: int * int * int -> int) = f (a, b, c)

let applyCurried (a: int) (b: int) (c: int) (f: int -> int -> int -> int) = f a b c

let makeTuple (a: 'a) (b: 'b) (c: 'c) = (a, b, c)

let makeTupleTyped a b c = (a + 0, b + 0.0, c + "")

let sumThree (add: 'a -> 'a -> 'a) (a: 'a) (b: 'a) (c: 'a) = add (add a b) c

let sumThreeInt: int -> int -> int -> int = sumThree (+)

let sumThreeFloat: float -> float -> float -> float = sumThree (+)

let sumThreeString: string -> string -> string -> string = sumThree (+)

let evenPowers = [ for x in [ 1..10 ] do if x % 2 = 0 then yield (x, x * x, x * x * x) ]

let rec squaresIf (items: int list) =
    if items.IsEmpty then []
    else items.Head * items.Head :: squaresIf items.Tail

let rec squaresMatch =
    function
    | [] -> []
    | head :: tail -> head * head :: squaresMatch tail

let numbers = [ 5; -2; 8; 3; -7; 4; 1; 6 ]

let isPositive x = x > 0

let square x = x * x

let aggregateNested items = List.sum (List.map square (List.filter isPositive (List.sort items)))

let foldNested items = List.fold (+) 0 (List.map square (List.filter isPositive (List.sort items)))

let zipNested items =
    List.zip
        (List.sort (List.filter isPositive items))
        (List.map square (List.sort (List.filter isPositive items)))

let aggregatePipe items =
    items |> List.sort |> List.filter isPositive |> List.map square |> List.sum

let foldPipe items =
    items |> List.sort |> List.filter isPositive |> List.map square |> List.fold (+) 0

let zipPipe items =
    items
    |> List.filter isPositive
    |> List.sort
    |> List.map square
    |> List.zip (items |> List.filter isPositive |> List.sort)

let aggregateCompose = List.sort >> List.filter isPositive >> List.map square >> List.sum

let foldCompose = List.sort >> List.filter isPositive >> List.map square >> List.fold (+) 0

let zipCompose items =
    let prepare = List.filter isPositive >> List.sort
    let addSquares = List.map square >> List.zip (prepare items)
    (prepare >> addSquares) items

let printCombinations aggregate fold zip =
    printfn "Сумма квадратов положительных (sum):  %d" (aggregate numbers)
    printfn "Сумма квадратов положительных (fold): %d" (fold numbers)
    printfn "Числа и их квадраты (zip): %A" (zip numbers)

[<EntryPoint>]
let main _ =
    Console.OutputEncoding <- Text.Encoding.UTF8

    printfn "1. Функция возвращает кортеж"
    printfn "Параметры в виде кортежа: %A" (sumAndProductTupled (3, 4))
    printfn "Каррированные параметры:  %A" (sumAndProductCurried 3 4)

    printfn "\n2. Рекурсивная сумма чисел от 1 до 100"
    printfn "%d" (sumRange 1 100)

    printfn "\n3. Та же сумма с хвостовой рекурсией"
    printfn "%d" (sumRangeTail 1 100)

    printfn "\n4. Конечный автомат: проигрыватель"
    printfn "Итоговое состояние: %s" (stopped [ "play"; "pause"; "play"; "stop"; "play"; "pause" ])

    printfn "\n5. Сумма трёх чисел через лямбда-выражение"
    printfn "Кортеж:             %d" (applyTupled (1, 2, 3) (fun (a, b, c) -> a + b + c))
    printfn "Каррированный вид:  %d" (applyCurried 1 2 3 (fun a b c -> a + b + c))

    printfn "\n6. Кортеж из трёх параметров"
    printfn "Обобщённые типы:    %A" (makeTuple 'a' true [ 1; 2 ])
    printfn "int, float, string: %A" (makeTupleTyped 1 2.5 "три")

    printfn "\n7. Сложение трёх аргументов"
    printfn "int:    %d" (sumThreeInt 1 2 3)
    printfn "float:  %.2f" (sumThreeFloat 1.5 2.25 3.0)
    printfn "string: %s" (sumThreeString "ф" "у" "нкция")

    printfn "\n8. Чётные числа, квадраты и кубы"
    printfn "%A" evenPowers

    printfn "\n9. Квадраты элементов списка"
    printfn "if:                       %A" (squaresIf [ 1; 2; 3; 4; 5 ])
    printfn "сопоставление с образцом: %A" (squaresMatch [ 1; 2; 3; 4; 5 ])

    printfn "\n10. Комбинации функций для списка %A" numbers
    printCombinations aggregateNested foldNested zipNested

    printfn "\n11. То же с оператором |>"
    printCombinations aggregatePipe foldPipe zipPipe

    printfn "\n12. То же с оператором >>"
    printCombinations aggregateCompose foldCompose zipCompose
    0
