import math
import sys
from dataclasses import dataclass


@dataclass(frozen=True)
class NotBiquadratic:
    pass


@dataclass(frozen=True)
class NoRoots:
    d: float


@dataclass(frozen=True)
class Roots:
    d: float
    values: tuple


def parse_coef(value):
    try:
        coef = float(value)
    except ValueError:
        return None
    return coef if math.isfinite(coef) else None


def read_coef(name, value=None):
    match value:
        case None:
            return read_coef(name, input(f'{name} = '))
        case text:
            match parse_coef(text):
                case None:
                    print(f'Коэффициент {name} задан некорректно: {text}')
                    return read_coef(name)
                case coef:
                    return coef


def roots_of_square(t):
    match t:
        case t if t > 0:
            return (-math.sqrt(t), math.sqrt(t))
        case t if t == 0:
            return (0.0,)
        case _:
            return ()


def solve(a, b, c):
    match (a, b * b - 4 * a * c):
        case (0, _):
            return NotBiquadratic()
        case (_, d) if d < 0:
            return NoRoots(d)
        case (_, d):
            squares = {(-b + sign * math.sqrt(d)) / (2 * a) for sign in (1, -1)}
            values = tuple(sorted(x for t in squares for x in roots_of_square(t)))
            return Roots(d, values) if values else NoRoots(d)


def describe(result):
    match result:
        case NotBiquadratic():
            return 'A = 0, уравнение не является биквадратным'
        case NoRoots(d):
            return f'Дискриминант = {d}\nДействительных корней нет'
        case Roots(d, values):
            lines = '\n'.join(map(lambda x: f'x = {x}', values))
            return (f'Дискриминант = {d}\n'
                    f'Количество действительных корней: {len(values)}\n{lines}')


def main(args):
    print('Уравнение вида A*x^4 + B*x^2 + C = 0')
    values = (args + [None] * 3)[:3]
    print(describe(solve(*map(read_coef, 'ABC', values))))


if __name__ == '__main__':
    main(sys.argv[1:])
