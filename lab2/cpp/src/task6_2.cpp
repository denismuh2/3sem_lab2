#include "tasks.h"
#include "hash_table.h"

#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>

// Задание 6.2, Расширение таблиц вдвое при заполнении на 90% и повторный rehash.
void hashResizeDemo(std::istream& input, std::ostream& output) {
    std::size_t initialCapacity;
    int n;
    if (!(input >> initialCapacity >> n) || initialCapacity < 4 || n < 0)
        throw std::runtime_error("формат: начальная_ёмкость количество_пар, затем пары ключ значение");
    ChainHashTable chain(initialCapacity);
    CuckooHashTable cuckoo(initialCapacity);
    std::vector<std::string> keys;
    keys.reserve(static_cast<std::size_t>(n));
    for (int i = 0; i < n; ++i) {
        std::string key, value;
        if (!(input >> key >> value)) throw std::runtime_error("не удалось прочитать пару ключ-значение");
        chain.put(key, value);
        cuckoo.put(key, value);
        keys.push_back(key);
    }
    bool chainOK = true, cuckooOK = true;
    std::string value;
    for (const auto& key : keys) {
        chainOK = chain.get(key, value) && chainOK;
        cuckooOK = cuckoo.get(key, value) && cuckooOK;
    }
    output << "Метод цепочек: элементов=" << chain.size() << ", новая ёмкость=" << chain.capacity()
           << ", коэффициент заполнения=" << chain.loadFactor() << ", данные сохранены=" << (chainOK ? "true" : "false") << '\n';
    output << "Хеширование кукушкой: элементов=" << cuckoo.size() << ", новая ёмкость=" << cuckoo.capacity()
           << ", коэффициент заполнения=" << cuckoo.loadFactor() << ", данные сохранены=" << (cuckooOK ? "true" : "false") << '\n';
}
