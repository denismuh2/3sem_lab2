#include "tasks.h"
#include "dlist.h"
#include "hash_table.h"

#include <iostream>
#include <stdexcept>
#include <string>

// Задание 7, LRU-кэш: индекс ключей + двусвязный список порядка использования.
void runLRU(std::istream& input, std::ostream& output) {
    int capacity, queries;
    if (!(input >> capacity >> queries) || capacity < 0 || queries < 0)
        throw std::runtime_error("формат: ёмкость_кэша количество_запросов");
    DList order;
    ChainHashTable index(8);
    bool firstOutput = true;
    for (int i = 0; i < queries; ++i) {
        std::string command, key;
        if (!(input >> command >> key)) throw std::runtime_error("не удалось прочитать запрос");
        if (command == "SET") {
            std::string value;
            if (!(input >> value)) throw std::runtime_error("для SET требуется значение");
            std::string oldValue;
            void* rawNode = nullptr;
            if (index.get(key, oldValue, &rawNode)) {
                auto* node = static_cast<DList::Node*>(rawNode);
                index.put(key, value, node);
                order.moveToTail(node);
            } else if (capacity > 0) {
                if (static_cast<int>(order.length()) == capacity) {
                    std::string oldest;
                    if (order.delHead(oldest)) index.erase(oldest);
                }
                DList::Node* node = order.pushTail(key);
                index.put(key, value, node);
            }
        } else if (command == "GET") {
            if (!firstOutput) output << ' ';
            firstOutput = false;
            std::string value;
            void* rawNode = nullptr;
            if (!index.get(key, value, &rawNode)) output << -1;
            else { output << value; order.moveToTail(static_cast<DList::Node*>(rawNode)); }
        } else throw std::runtime_error("неизвестная операция кэша: " + command);
    }
    output << '\n';
}
