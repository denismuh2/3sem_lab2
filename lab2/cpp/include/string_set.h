#pragma once

#include <cstddef>
#include <memory>
#include <string>

#include "flist.h"

class StringSet {
public:
    bool add(const std::string& value);
    bool remove(const std::string& value);
    bool contains(const std::string& value) const;

    template <class Visitor>
    void forEach(Visitor visit) const {
        for (std::size_t i = 0; i < capacity; ++i) {
            buckets[i].forEach(visit);
        }
    }

private:
    std::size_t capacity = 8;
    std::size_t size = 0;
    std::unique_ptr<FList[]> buckets = std::make_unique<FList[]>(capacity);

    static std::size_t index(const std::string& value, std::size_t capacity);
    void grow();
};
