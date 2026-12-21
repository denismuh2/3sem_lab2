#include "tasks.h"
#include "bst.h"

#include <iostream>
#include <stdexcept>

// Задание 5, Вывод вершин BST, имеющих двух детей, по возрастанию.
void treeTask(std::istream& input, std::ostream& output) {
    BinarySearchTree tree;
    long long value;
    bool terminated = false;
    while (input >> value) {
        if (value == 0) { terminated = true; break; }
        tree.insert(value);
    }
    if (!terminated && !input.eof()) throw std::runtime_error("ошибка чтения последовательности");
    const auto nodes = tree.nodesWithTwoChildren();
    if (nodes.empty()) output << "Вершин с двумя детьми нет";
    else for (std::size_t i = 0; i < nodes.size(); ++i) output << (i ? " " : "") << nodes[i];
    output << '\n';
}
