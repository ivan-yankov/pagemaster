// Spike 004, S0.6 negative case: figure(scope: "parent") with placement none.
// The 0.15.1 docs say scope "has no effect if placement is none";
// the compiler rejects it instead (see errors/err-figure-parent-noplacement.txt).
#set page(columns: 2)
#figure(scope: "parent", rect(width: 100%, height: 20pt), caption: [x])
