#include "tasks.h"
#include "array.h"

#include <iostream>
#include <stdexcept>
#include <string>
#include <unordered_map>
#include <vector>

// Задание 4, вариант 2. Поиск всех непрерывных подмассивов с заданной суммой.
void subarrayTask(std::istream& input, std::ostream& output) {
    int n;
    if (!(input >> n) || n < 0) throw std::runtime_error("ожидается количество элементов массива");
    Array array;
    for (int i = 0; i < n; ++i) {
        long long value;
        if (!(input >> value)) throw std::runtime_error("не удалось прочитать элемент массива");
        array.push(std::to_string(value));
    }
    long long target;
    if (!(input >> target)) throw std::runtime_error("не задана целевая сумма");

    // Для каждого префиксного значения сохраняем все позиции его появления.
    std::unordered_map<long long, std::vector<int>> prefixPositions;
    prefixPositions[0].push_back(-1);
    long long prefix = 0;
    int found = 0;
    for (int end = 0; end < n; ++end) {
        std::string token;
        array.get(end, token);
        prefix += std::stoll(token);
        auto it = prefixPositions.find(prefix - target);
        if (it != prefixPositions.end()) {
            for (int startBefore : it->second) {
                if (found++) output << "; ";
                output << '[';
                for (int j = startBefore + 1; j <= end; ++j) {
                    std::string element; array.get(j, element);
                    if (j > startBefore + 1) output << ", ";
                    output << element;
                }
                output << ']';
            }
        }
        prefixPositions[prefix].push_back(end);
    }
    if (!found) output << "Подмассивы не найдены";
    else output << "\nКоличество подмассивов: " << found;
    output << '\n';
}
