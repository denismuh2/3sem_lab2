#include "hash_table.h"

#include <algorithm>

ChainHashTable::ChainHashTable(std::size_t capacity)
    : buckets(std::max<std::size_t>(4, capacity)) {}

std::uint64_t ChainHashTable::hash(const std::string& key) {
    std::uint64_t h = 14695981039346656037ULL;
    for (unsigned char c : key) { h ^= c; h *= 1099511628211ULL; }
    return h;
}

std::size_t ChainHashTable::index(const std::string& key) const {
    return static_cast<std::size_t>(hash(key) % buckets.size());
}

double ChainHashTable::loadFactor() const {
    return static_cast<double>(count) / static_cast<double>(buckets.size());
}

bool ChainHashTable::put(const std::string& key, const std::string& value, void* payload) {
    auto& chain = buckets[index(key)];
    for (auto& item : chain) {
        ++probeCount;
        if (item.key == key) { item.value = value; item.payload = payload; return false; }
    }
    if ((count + 1) * 10 >= buckets.size() * 9) rehash(buckets.size() * 2);
    buckets[index(key)].push_back({key, value, payload});
    ++count;
    return true;
}

bool ChainHashTable::get(const std::string& key, std::string& value, void** payload) const {
    ++probeCount; // доступ к корзине
    for (const auto& item : buckets[index(key)]) {
        ++probeCount;
        if (item.key == key) { value = item.value; if (payload) *payload = item.payload; return true; }
    }
    return false;
}

bool ChainHashTable::erase(const std::string& key) {
    auto& chain = buckets[index(key)];
    for (auto it = chain.begin(); it != chain.end(); ++it) {
        ++probeCount;
        if (it->key == key) { chain.erase(it); --count; return true; }
    }
    return false;
}

void ChainHashTable::rehash(std::size_t newCapacity) {
    auto old = std::move(buckets);
    buckets.clear(); buckets.resize(std::max<std::size_t>(4, newCapacity));
    count = 0;
    for (const auto& chain : old)
        for (const auto& item : chain) buckets[index(item.key)].push_back(item), ++count;
}

std::uint64_t CuckooHashTable::hash1(const std::string& key) {
    std::uint64_t h = 14695981039346656037ULL;
    for (unsigned char c : key) { h ^= c; h *= 1099511628211ULL; }
    return h;
}

std::uint64_t CuckooHashTable::hash2(const std::string& key) {
    std::uint64_t h = 7809847782465536322ULL;
    for (unsigned char c : key) { h ^= c; h *= 14029467366897019727ULL; }
    h ^= h >> 29; h *= 0x9e3779b97f4a7c15ULL; h ^= h >> 32;
    return h;
}

CuckooHashTable::CuckooHashTable(std::size_t capacity) {
    const std::size_t half = std::max<std::size_t>(2, (capacity + 1) / 2);
    first.resize(half); second.resize(half);
}

std::pair<std::size_t, std::size_t> CuckooHashTable::positions(const std::string& key) const {
    const std::size_t m = first.size();
    std::size_t a = static_cast<std::size_t>(hash1(key) % m);
    std::size_t b = static_cast<std::size_t>(hash2(key) % m);
    if (m > 1 && a == b) b = (b + 1) % m;
    return {a, b};
}

double CuckooHashTable::loadFactor() const {
    return static_cast<double>(count) / static_cast<double>(capacity());
}

std::vector<CuckooHashTable::Entry> CuckooHashTable::entries() const {
    std::vector<Entry> result; result.reserve(count);
    for (const auto& e : first) if (e.used) result.push_back(e);
    for (const auto& e : second) if (e.used) result.push_back(e);
    return result;
}

bool CuckooHashTable::get(const std::string& key, std::string& value) const {
    const auto [a, b] = positions(key);
    ++probeCount;
    if (first[a].used && first[a].key == key) { value = first[a].value; return true; }
    ++probeCount;
    if (second[b].used && second[b].key == key) { value = second[b].value; return true; }
    return false;
}

bool CuckooHashTable::place(Entry entry, std::vector<Entry>& a, std::vector<Entry>& b, Entry* leftover) const {
    bool inFirst = true;
    const std::size_t limit = 8 * (a.size() + b.size());
    for (std::size_t i = 0; i < limit; ++i) {
        const std::size_t p = static_cast<std::size_t>(hash1(entry.key) % a.size());
        std::size_t q = static_cast<std::size_t>(hash2(entry.key) % b.size());
        if (b.size() > 1 && p == q) q = (q + 1) % b.size();
        Entry& slot = inFirst ? a[p] : b[q];
        if (!slot.used) { slot = std::move(entry); return true; }
        std::swap(slot, entry);
        inFirst = !inFirst;
    }
    if (leftover) *leftover = std::move(entry);
    return false;
}

void CuckooHashTable::rebuild(const std::vector<Entry>& all, std::size_t baseCapacity) {
    std::size_t half = std::max<std::size_t>(2, (baseCapacity + 1) / 2);
    for (;;) {
        std::vector<Entry> a(half), b(half);
        bool ok = true;
        for (const auto& item : all) {
            if (!place(item, a, b)) { ok = false; break; }
        }
        if (ok) { first.swap(a); second.swap(b); count = all.size(); return; }
        half *= 2;
    }
}

bool CuckooHashTable::put(const std::string& key, const std::string& value) {
    const auto [a, b] = positions(key);
    if (first[a].used && first[a].key == key) { first[a].value = value; return false; }
    if (second[b].used && second[b].key == key) { second[b].value = value; return false; }
    if ((count + 1) * 10 >= capacity() * 9) {
        auto all = entries(); all.push_back({key, value, true});
        rebuild(all, capacity() * 2);
        return true;
    }
    Entry pending{key, value, true}, leftover;
    // Вставка с вытеснением непосредственно в таблицах. При цикле
    // собираем вытесненный элемент и перестраиваем таблицу вдвое больше.
    if (place(pending, first, second, &leftover)) { ++count; return true; }
    auto all = entries();
    all.push_back(std::move(leftover));
    rebuild(all, capacity() * 2);
    return true;
}

bool CuckooHashTable::erase(const std::string& key) {
    const auto [a, b] = positions(key);
    if (first[a].used && first[a].key == key) { first[a] = Entry{}; --count; return true; }
    if (second[b].used && second[b].key == key) { second[b] = Entry{}; --count; return true; }
    return false;
}
