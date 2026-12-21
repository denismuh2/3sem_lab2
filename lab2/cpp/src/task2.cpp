#include "commands.h"
#include "string_set.h"

#include <algorithm>
#include <fstream>
#include <sstream>
#include <stdexcept>
#include <vector>

// Задание 2. АТД «Множество»: SETADD, SETDEL, SET_AT.
std::string ExecuteQuery(const std::string& fileName, const std::string& query) {
    std::istringstream queryStream(query);
    std::string command, value, extra;
    if (!(queryStream >> command >> value) || (queryStream >> extra))
        throw std::runtime_error("ожидается команда и один элемент");

    StringSet set;
    std::ifstream input(fileName);
    std::string item;
    while (input >> item) set.add(item);

    bool changed = false;
    if (command == "SETADD") changed = set.add(value);
    else if (command == "SETDEL") changed = set.remove(value);
    else if (command == "SET_AT") return set.contains(value) ? "true" : "false";
    else throw std::runtime_error("неизвестная команда множества");

    if (changed) {
        std::vector<std::string> items;
        set.forEach([&](const std::string& element) { items.push_back(element); });
        std::sort(items.begin(), items.end());
        std::ofstream output(fileName, std::ios::trunc);
        if (!output) throw std::runtime_error("не удалось открыть файл множества для записи");
        for (const auto& element : items) output << element << '\n';
    }
    return changed ? "true" : "false";
}
