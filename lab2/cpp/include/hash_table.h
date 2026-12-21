#pragma once

#include <cstddef>
#include <cstdint>
#include <list>
#include <string>
#include <utility>
#include <vector>

// Хеш-таблица с разрешением коллизий методом цепочек.
class ChainHashTable {
public:
    explicit ChainHashTable(std::size_t capacity = 8);
    bool put(const std::string& key, const std::string& value, void* payload = nullptr);
    bool get(const std::string& key, std::string& value, void** payload = nullptr) const;
    bool erase(const std::string& key);
    std::size_t size() const { return count; }
    std::size_t capacity() const { return buckets.size(); }
    double loadFactor() const;
    std::size_t probes() const { return probeCount; }
    void resetProbes() const { probeCount = 0; }
private:
    struct Entry { std::string key, value; void* payload = nullptr; };
    std::vector<std::list<Entry>> buckets;
    std::size_t count = 0;
    mutable std::size_t probeCount = 0;
    static std::uint64_t hash(const std::string& key);
    std::size_t index(const std::string& key) const;
    void rehash(std::size_t newCapacity);
};

// Хеширование кукушкой: у каждого ключа две допустимые позиции.
class CuckooHashTable {
public:
    explicit CuckooHashTable(std::size_t capacity = 8);
    bool put(const std::string& key, const std::string& value);
    bool get(const std::string& key, std::string& value) const;
    bool erase(const std::string& key);
    std::size_t size() const { return count; }
    std::size_t capacity() const { return first.size() + second.size(); }
    double loadFactor() const;
    std::size_t probes() const { return probeCount; }
    void resetProbes() const { probeCount = 0; }
private:
    struct Entry { std::string key, value; bool used = false; };
    std::vector<Entry> first, second;
    std::size_t count = 0;
    mutable std::size_t probeCount = 0;
    static std::uint64_t hash1(const std::string& key);
    static std::uint64_t hash2(const std::string& key);
    std::pair<std::size_t, std::size_t> positions(const std::string& key) const;
    bool place(Entry entry, std::vector<Entry>& a, std::vector<Entry>& b, Entry* leftover = nullptr) const;
    void rebuild(const std::vector<Entry>& entries, std::size_t baseCapacity);
    std::vector<Entry> entries() const;
};
