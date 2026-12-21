#include "tasks.h"

#include "stack.h"
#include <cctype>
#include <climits>
#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>

namespace {
int precedence(const std::string& op) {
    if (op == "u+" || op == "u-") return 3;
    if (op == "*") return 2;
    if (op == "+" || op == "-") return 1;
    return 0;
}
long long checkedUnary(long long x, const std::string& op) {
    if (op == "u+") return x;
    if (x == LLONG_MIN) throw std::runtime_error("переполнение при унарном минусе");
    return -x;
}
long long checkedBinary(long long a, long long b, const std::string& op) {
    if (op == "+") {
        if ((b > 0 && a > LLONG_MAX - b) || (b < 0 && a < LLONG_MIN - b))
            throw std::runtime_error("переполнение целого числа");
        return a + b;
    }
    if (op == "-") {
        if ((b < 0 && a > LLONG_MAX + b) || (b > 0 && a < LLONG_MIN + b))
            throw std::runtime_error("переполнение целого числа");
        return a - b;
    }
    if (op == "*") {
        if (a == 0 || b == 0) return 0;
        if ((a == -1 && b == LLONG_MIN) || (b == -1 && a == LLONG_MIN))
            throw std::runtime_error("переполнение целого числа");
        if (a > 0) {
            if ((b > 0 && a > LLONG_MAX / b) || (b < 0 && b < LLONG_MIN / a))
                throw std::runtime_error("переполнение целого числа");
        } else {
            if ((b > 0 && a < LLONG_MIN / b) || (b < 0 && a < LLONG_MAX / b))
                throw std::runtime_error("переполнение целого числа");
        }
        return a * b;
    }
    throw std::runtime_error("неизвестная операция");
}
}

// Задание 1, вариант 1. Вычисление арифметического выражения при помощи стека.
void arithmetic(std::istream& input, std::ostream& output) {
    const std::string expression((std::istreambuf_iterator<char>(input)), {});
    Stack operators;
    std::vector<long long> values;
    bool needOperand = true;
    std::size_t i = 0;

    auto applyTop = [&]() {
        std::string op;
        if (!operators.pop(op) || op == "(") throw std::runtime_error("ошибка выражения");
        if (op == "u+" || op == "u-") {
            if (values.empty()) throw std::runtime_error("не хватает операнда");
            values.back() = checkedUnary(values.back(), op);
            return;
        }
        if (values.size() < 2) throw std::runtime_error("для операции нужны два операнда");
        const long long b = values.back(); values.pop_back();
        const long long a = values.back(); values.pop_back();
        values.push_back(checkedBinary(a, b, op));
    };

    while (i < expression.size()) {
        const unsigned char c = static_cast<unsigned char>(expression[i]);
        if (std::isspace(c)) { ++i; continue; }
        if (std::isdigit(c)) {
            if (!needOperand) throw std::runtime_error("между числами отсутствует операция");
            std::size_t start = i;
            while (i < expression.size() && std::isdigit(static_cast<unsigned char>(expression[i]))) ++i;
            long long value = 0;
            try { value = std::stoll(expression.substr(start, i - start)); }
            catch (...) { throw std::runtime_error("число выходит за допустимый диапазон"); }
            values.push_back(value);
            needOperand = false;
            std::string top;
            while (operators.peek(top) && (top == "u+" || top == "u-")) applyTop();
            continue;
        }
        if (c == '(') {
            if (!needOperand) throw std::runtime_error("перед '(' отсутствует операция");
            operators.push("("); ++i; continue;
        }
        if (c == ')') {
            if (needOperand) throw std::runtime_error("пустые скобки или отсутствующий операнд");
            std::string top;
            while (operators.peek(top) && top != "(") applyTop();
            if (!operators.pop(top) || top != "(") throw std::runtime_error("лишняя закрывающая скобка");
            ++i; needOperand = false;
            while (operators.peek(top) && (top == "u+" || top == "u-")) applyTop();
            continue;
        }
        if (c == '+' || c == '-' || c == '*') {
            const std::string op(1, static_cast<char>(c));
            if (needOperand) {
                if (c == '*') throw std::runtime_error("умножение не может быть унарным");
                operators.push(c == '+' ? "u+" : "u-"); ++i; continue;
            }
            std::string top;
            while (operators.peek(top) && top != "(" && precedence(top) >= precedence(op)) applyTop();
            operators.push(op); needOperand = true; ++i; continue;
        }
        throw std::runtime_error("недопустимый символ в выражении");
    }

    if (values.empty() || needOperand) throw std::runtime_error("неполное выражение");
    std::string top;
    while (operators.peek(top)) {
        if (top == "(") throw std::runtime_error("непарная открывающая скобка");
        applyTop();
    }
    if (values.size() != 1) throw std::runtime_error("ошибка структуры выражения");
    output << values.back() << '\n';
}
