#include "string_set.h"

#include <cstdint>

std::size_t StringSet::index(const std::string& value, std::size_t capacity) {
    std::uint64_t hash = 14695981039346656037ULL;
    for (unsigned char byte : value) {
        hash ^= byte;
        hash *= 1099511628211ULL;
    }
    return hash % capacity;
}

void StringSet::grow() {
    const std::size_t newCapacity = capacity * 2;
    auto newBuckets = std::make_unique<FList[]>(newCapacity);
    // После роста заново вычисляем корзину каждого элемента
    forEach([&](const std::string& value) {
        newBuckets[index(value, newCapacity)].pushHead(value);
    });
    buckets.swap(newBuckets);
    capacity = newCapacity;
}

bool StringSet::add(const std::string& value) {
    if (contains(value)) {
        return false;
    }
    if (size >= capacity * 3 / 4) {
        grow();
    }
    buckets[index(value, capacity)].pushHead(value);
    ++size;
    return true;
}

bool StringSet::remove(const std::string& value) {
    if (!buckets[index(value, capacity)].delValue(value)) {
        return false;
    }
    --size;
    return true;
}

bool StringSet::contains(const std::string& value) const {
    return buckets[index(value, capacity)].find(value);
}
