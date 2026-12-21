#include "tasks.h"
#include "string_set.h"

#include <algorithm>
#include <cstdint>
#include <cstdlib>
#include <cstdint>
#include <iostream>
#include <limits>
#include <stdexcept>
#include <string>
#include <vector>
#include <utility>

// Задание 3, Минимальная разница сумм двух непересекающихся подмножеств.
void partitionTask(std::istream& input, std::ostream& output) {
    int n;
    if (!(input >> n) || n < 0) throw std::runtime_error("ожидается неотрицательное количество чисел");
    StringSet set;
    for (int i = 0; i < n; ++i) {
        long long value;
        if (!(input >> value) || value <= 0) throw std::runtime_error("элементы должны быть натуральными числами");
        set.add(std::to_string(value));
    }
    std::vector<long long> values;
    set.forEach([&](const std::string& s) { values.push_back(std::stoll(s)); });
    std::sort(values.begin(), values.end(), std::greater<long long>());
    long long total = 0;
    for (long long value : values) {
        if (total > std::numeric_limits<long long>::max() - value) throw std::runtime_error("сумма слишком велика");
        total += value;
    }
    const long long target = total / 2;
    std::vector<bool> selected(values.size(), false);
    if (target <= 5000000) {
        const int dpTarget = static_cast<int>(target);
        std::vector<int> previous(dpTarget + 1, -1), chosen(dpTarget + 1, -1);
        previous[0] = 0;
        for (int i = 0; i < static_cast<int>(values.size()); ++i) {
            if (values[i] > target) continue;
            const int x = static_cast<int>(values[i]);
            for (int sum = dpTarget; sum >= x; --sum) {
                if (previous[sum] == -1 && previous[sum - x] != -1) {
                    previous[sum] = sum - x;
                    chosen[sum] = i;
                }
            }
        }
        int best = dpTarget;
        while (best > 0 && previous[best] == -1) --best;
        for (int sum = best; sum > 0; sum = previous[sum]) {
            const int index = chosen[sum];
            if (index < 0) throw std::runtime_error("не удалось восстановить подмножество");
            selected[index] = true;
        }
    } else if (values.size() <= 40) {
        // Точное решение методом meet-in-the-middle для большой суммы и небольшого n.
        const std::size_t n1 = values.size() / 2, n2 = values.size() - n1;
        using SumMask = std::pair<long long, std::uint64_t>;
        std::vector<SumMask> rightSums;
        const std::uint64_t count2 = std::uint64_t{1} << n2;
        rightSums.reserve(static_cast<std::size_t>(count2));
        for (std::uint64_t mask = 0; mask < count2; ++mask) {
            long long sum = 0;
            for (std::size_t i = 0; i < n2; ++i) if (mask & (std::uint64_t{1} << i)) sum += values[n1 + i];
            rightSums.push_back({sum, mask});
        }
        std::sort(rightSums.begin(), rightSums.end(), [](const SumMask& a, const SumMask& b) { return a.first < b.first; });
        const std::uint64_t count1 = std::uint64_t{1} << n1;
        long long bestSum = -1;
        std::uint64_t bestMask1 = 0, bestMask2 = 0;
        for (std::uint64_t mask = 0; mask < count1; ++mask) {
            long long sum = 0;
            for (std::size_t i = 0; i < n1; ++i) if (mask & (std::uint64_t{1} << i)) sum += values[i];
            const long long remaining = target - sum;
            auto it = std::upper_bound(rightSums.begin(), rightSums.end(), remaining,
                [](long long v, const SumMask& item) { return v < item.first; });
            if (it != rightSums.begin()) {
                --it;
                if (sum + it->first > bestSum) { bestSum = sum + it->first; bestMask1 = mask; bestMask2 = it->second; }
            }
        }
        for (std::size_t i = 0; i < n1; ++i) selected[i] = (bestMask1 & (std::uint64_t{1} << i)) != 0;
        for (std::size_t i = 0; i < n2; ++i) selected[n1 + i] = (bestMask2 & (std::uint64_t{1} << i)) != 0;
    } else {
        throw std::runtime_error("для суммы больше 10000000 требуется не более 40 различных элементов");
    }
    std::vector<long long> left, right;
    long long leftSum = 0, rightSum = 0;
    for (std::size_t i = 0; i < values.size(); ++i) {
        if (selected[i]) { left.push_back(values[i]); leftSum += values[i]; }
        else { right.push_back(values[i]); rightSum += values[i]; }
    }
    auto printSet = [&](const std::vector<long long>& group) {
        output << '{';
        for (std::size_t i = 0; i < group.size(); ++i) output << (i ? ", " : "") << group[i];
        output << '}';
    };
    output << "Подмножество 1: "; printSet(left); output << " (сумма " << leftSum << ")\n";
    output << "Подмножество 2: "; printSet(right); output << " (сумма " << rightSum << ")\n";
    output << "Разница сумм: " << std::llabs(leftSum - rightSum) << '\n';
}
