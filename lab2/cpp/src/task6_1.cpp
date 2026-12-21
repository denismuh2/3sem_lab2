#include "tasks.h"
#include "hash_table.h"

#include <chrono>
#include <iomanip>
#include <iostream>
#include <string>
#include <stdexcept>

// Задание 6.1, Эмпирическое сравнение метода цепочек и хеширования кукушкой.
void hashBenchmark(std::istream&, std::ostream& output) {
    const int sizes[] = {1000, 5000, 10000};
    output << "Количество ключей | Метод цепочек: вставка, успешный поиск, неуспешный поиск | Кукушка: вставка, успешный поиск, неуспешный поиск\n";
    output << std::fixed << std::setprecision(3);
    for (int n : sizes) {
        ChainHashTable chain(8);
        CuckooHashTable cuckoo(8);
        auto start = std::chrono::steady_clock::now();
        for (int i = 0; i < n; ++i) chain.put("key_" + std::to_string(i), std::to_string(i));
        const auto chainInsert = std::chrono::duration<double, std::micro>(std::chrono::steady_clock::now() - start).count();
        start = std::chrono::steady_clock::now();
        for (int i = 0; i < n; ++i) cuckoo.put("key_" + std::to_string(i), std::to_string(i));
        const auto cuckooInsert = std::chrono::duration<double, std::micro>(std::chrono::steady_clock::now() - start).count();

        std::string value;
        chain.resetProbes(); cuckoo.resetProbes();
        for (int i = 0; i < n; ++i) { if (!chain.get("key_" + std::to_string(i), value)) throw std::runtime_error("ошибка поиска в цепочках"); }
        const double chainHit = static_cast<double>(chain.probes()) / n;
        for (int i = 0; i < n; ++i) { if (!cuckoo.get("key_" + std::to_string(i), value)) throw std::runtime_error("ошибка поиска в таблице кукушки"); }
        const double cuckooHit = static_cast<double>(cuckoo.probes()) / n;
        chain.resetProbes(); cuckoo.resetProbes();
        for (int i = 0; i < n; ++i) chain.get("absent_" + std::to_string(i), value);
        const double chainMiss = static_cast<double>(chain.probes()) / n;
        for (int i = 0; i < n; ++i) cuckoo.get("absent_" + std::to_string(i), value);
        const double cuckooMiss = static_cast<double>(cuckoo.probes()) / n;
        output << n << " | " << chainInsert << " us, " << chainHit << ", " << chainMiss
               << " | " << cuckooInsert << " us, " << cuckooHit << ", " << cuckooMiss << '\n';
    }
}
