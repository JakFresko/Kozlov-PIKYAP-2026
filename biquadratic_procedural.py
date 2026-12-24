import math
import sys


def get_coef(index, name):
    prompt = f'{name} = '
    value = sys.argv[index] if len(sys.argv) > index else input(prompt)
    while True:
        try:
            coef = float(value)
            if math.isfinite(coef):
                return coef
        except ValueError:
            pass
        print(f'Коэффициент {name} задан некорректно: {value}')
        value = input(prompt)


def get_discriminant(a, b, c):
    return b * b - 4 * a * c


def get_roots(a, b, d):
    if d < 0:
        return []
    roots = set()
    for t in ((-b + math.sqrt(d)) / (2 * a), (-b - math.sqrt(d)) / (2 * a)):
        if t > 0:
            roots.add(math.sqrt(t))
            roots.add(-math.sqrt(t))
        elif t == 0:
            roots.add(0.0)
    return sorted(roots)


def print_roots(roots):
    if len(roots) == 0:
        print('Действительных корней нет')
        return
    print(f'Количество действительных корней: {len(roots)}')
    for x in roots:
        print(f'x = {x}')


def main():
    print('Уравнение вида A*x^4 + B*x^2 + C = 0')
    a = get_coef(1, 'A')
    b = get_coef(2, 'B')
    c = get_coef(3, 'C')
    if a == 0:
        print('A = 0, уравнение не является биквадратным')
        return
    d = get_discriminant(a, b, c)
    print(f'Дискриминант = {d}')
    print_roots(get_roots(a, b, d))


if __name__ == '__main__':
    main()
