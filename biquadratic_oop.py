import math
import sys


class CoefReader:
    def __init__(self, args):
        self.args = args

    def read(self, index, name):
        prompt = f'{name} = '
        value = self.args[index] if len(self.args) > index else input(prompt)
        while not self.is_correct(value):
            print(f'Коэффициент {name} задан некорректно: {value}')
            value = input(prompt)
        return float(value)

    @staticmethod
    def is_correct(value):
        try:
            return math.isfinite(float(value))
        except ValueError:
            return False


class BiquadraticEquation:
    def __init__(self, a, b, c):
        if a == 0:
            raise ValueError('A = 0, уравнение не является биквадратным')
        self.a = a
        self.b = b
        self.c = c

    @property
    def discriminant(self):
        return self.b * self.b - 4 * self.a * self.c

    @property
    def roots(self):
        d = self.discriminant
        if d < 0:
            return []
        roots = set()
        for sign in (1, -1):
            t = (-self.b + sign * math.sqrt(d)) / (2 * self.a)
            if t > 0:
                roots.update((math.sqrt(t), -math.sqrt(t)))
            elif t == 0:
                roots.add(0.0)
        return sorted(roots)


class EquationPrinter:
    def __init__(self, equation):
        self.equation = equation

    def print(self):
        print(f'Дискриминант = {self.equation.discriminant}')
        roots = self.equation.roots
        if len(roots) == 0:
            print('Действительных корней нет')
            return
        print(f'Количество действительных корней: {len(roots)}')
        for x in roots:
            print(f'x = {x}')


def main():
    print('Уравнение вида A*x^4 + B*x^2 + C = 0')
    reader = CoefReader(sys.argv[1:])
    coefs = [reader.read(i, name) for i, name in enumerate('ABC')]
    try:
        equation = BiquadraticEquation(*coefs)
    except ValueError as error:
        print(error)
        return
    EquationPrinter(equation).print()


if __name__ == '__main__':
    main()
