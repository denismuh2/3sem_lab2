#pragma once

#include <vector>

class BinarySearchTree {
public:
    BinarySearchTree() = default;
    ~BinarySearchTree();
    BinarySearchTree(const BinarySearchTree&) = delete;
    BinarySearchTree& operator=(const BinarySearchTree&) = delete;
    void insert(long long value);
    std::vector<long long> nodesWithTwoChildren() const;
private:
    struct Node { long long value; Node* left = nullptr; Node* right = nullptr; explicit Node(long long v) : value(v) {} };
    Node* root = nullptr;
    static void destroy(Node* node);
    static void collect(Node* node, std::vector<long long>& result);
};
