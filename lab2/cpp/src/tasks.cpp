#include "tasks.h"

#include <utility>

bool runTask(const std::string& number, std::istream& input, std::ostream& output) {
    using Task = void (*)(std::istream&, std::ostream&);
    const std::pair<const char*, Task> tasks[] = {
        {"1", arithmetic}, {"3", partitionTask}, {"4", subarrayTask},
        {"5", treeTask}, {"6.1", hashBenchmark}, {"6.2", hashResizeDemo}, {"7", runLRU}
    };
    for (const auto& task : tasks) {
        if (number == task.first) { task.second(input, output); return true; }
    }
    return false;
}
