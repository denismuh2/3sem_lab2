#pragma once

#include <string>

#include "dlist.h"

struct LruEntry {
    std::string value;
    DList::Node* node = nullptr;
};
