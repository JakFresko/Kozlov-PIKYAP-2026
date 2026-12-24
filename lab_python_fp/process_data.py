import json
import sys
from pathlib import Path

from cm_timer import cm_timer_1
from field import field
from gen_random import gen_random
from print_result import print_result
from unique import Unique

path = sys.argv[1] if len(sys.argv) > 1 else Path(__file__).with_name('data_light.json')

with open(path, encoding='utf-8') as f:
    data = json.load(f)


@print_result
def f1(arg):
    return sorted(Unique(field(arg, 'job-name'), ignore_case=True), key=str.lower)


@print_result
def f2(arg):
    return list(filter(lambda job: job.lower().startswith('программист'), arg))


@print_result
def f3(arg):
    return list(map(lambda job: f'{job} с опытом Python', arg))


@print_result
def f4(arg):
    salaries = gen_random(len(arg), 100000, 200000)
    return [f'{job}, зарплата {salary} руб.' for job, salary in zip(arg, salaries)]


if __name__ == '__main__':
    with cm_timer_1():
        f4(f3(f2(f1(data))))
