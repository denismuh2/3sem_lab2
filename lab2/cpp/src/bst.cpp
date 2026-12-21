#include "bst.h"

BinarySearchTree::~BinarySearchTree() { destroy(root); }

void BinarySearchTree::destroy(Node* node) {
    if (!node) return;
    destroy(node->left); destroy(node->right); delete node;
}

void BinarySearchTree::insert(long long value) {
    Node** link = &root;
    while (*link) {
        if (value < (*link)->value) link = &(*link)->left;
        else if (value > (*link)->value) link = &(*link)->right;
        else return;
    }
    *link = new Node(value);
}

void BinarySearchTree::collect(Node* node, std::vector<long long>& result) {
    if (!node) return;
    collect(node->left, result);
    if (node->left && node->right) result.push_back(node->value);
    collect(node->right, result);
}

std::vector<long long> BinarySearchTree::nodesWithTwoChildren() const {
    std::vector<long long> result; collect(root, result); return result;
}
