// Spike 004, S0.6 negative case: place(scope: "parent") without float.
// Documented: "parent-scoped placement is currently only supported if float is true".
#set page(columns: 2)
#place(top, scope: "parent")[$ x = 1 $]
