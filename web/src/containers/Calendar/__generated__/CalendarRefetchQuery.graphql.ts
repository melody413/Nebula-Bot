/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ConcreteRequest } from "relay-runtime";

import { FragmentRefs } from "relay-runtime";
export type ReleaseFilter = {
    date?: DateFilter | null | undefined;
};
export type DateFilter = {
    begin: string;
    end: string;
};
export type CalendarRefetchQueryVariables = {
    after?: string | null | undefined;
    filters?: ReleaseFilter | null | undefined;
    first?: number | null | undefined;
};
export type CalendarRefetchQueryResponse = {
    readonly " $fragmentRefs": FragmentRefs<"Calendar_query">;
};
export type CalendarRefetchQuery = {
    readonly response: CalendarRefetchQueryResponse;
    readonly variables: CalendarRefetchQueryVariables;
};



/*
query CalendarRefetchQuery(
  $after: String
  $filters: ReleaseFilter
  $first: Int = 10
) {
  ...Calendar_query_1XoDko
}

fragment Calendar_query_1XoDko on Query {
  releases(first: $first, after: $after, filters: $filters) {
    edges {
      node {
        name
        image
        stores(first: 10) {
          edges {
            node {
              name
              date
            }
          }
        }
        id
      }
    }
  }
}
*/

const node: ConcreteRequest = (function(){
var v0 = [
  {
    "defaultValue": null,
    "kind": "LocalArgument",
    "name": "after"
  },
  {
    "defaultValue": null,
    "kind": "LocalArgument",
    "name": "filters"
  },
  {
    "defaultValue": 10,
    "kind": "LocalArgument",
    "name": "first"
  }
],
v1 = [
  {
    "kind": "Variable",
    "name": "after",
    "variableName": "after"
  },
  {
    "kind": "Variable",
    "name": "filters",
    "variableName": "filters"
  },
  {
    "kind": "Variable",
    "name": "first",
    "variableName": "first"
  }
],
v2 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "name",
  "storageKey": null
};
return {
  "fragment": {
    "argumentDefinitions": (v0/*: any*/),
    "kind": "Fragment",
    "metadata": null,
    "name": "CalendarRefetchQuery",
    "selections": [
      {
        "args": (v1/*: any*/),
        "kind": "FragmentSpread",
        "name": "Calendar_query"
      }
    ],
    "type": "Query",
    "abstractKey": null
  },
  "kind": "Request",
  "operation": {
    "argumentDefinitions": (v0/*: any*/),
    "kind": "Operation",
    "name": "CalendarRefetchQuery",
    "selections": [
      {
        "alias": null,
        "args": (v1/*: any*/),
        "concreteType": "ReleaseConnection",
        "kind": "LinkedField",
        "name": "releases",
        "plural": false,
        "selections": [
          {
            "alias": null,
            "args": null,
            "concreteType": "ReleaseEdge",
            "kind": "LinkedField",
            "name": "edges",
            "plural": true,
            "selections": [
              {
                "alias": null,
                "args": null,
                "concreteType": "Release",
                "kind": "LinkedField",
                "name": "node",
                "plural": false,
                "selections": [
                  (v2/*: any*/),
                  {
                    "alias": null,
                    "args": null,
                    "kind": "ScalarField",
                    "name": "image",
                    "storageKey": null
                  },
                  {
                    "alias": null,
                    "args": [
                      {
                        "kind": "Literal",
                        "name": "first",
                        "value": 10
                      }
                    ],
                    "concreteType": "StoreConnection",
                    "kind": "LinkedField",
                    "name": "stores",
                    "plural": false,
                    "selections": [
                      {
                        "alias": null,
                        "args": null,
                        "concreteType": "StoreEdge",
                        "kind": "LinkedField",
                        "name": "edges",
                        "plural": true,
                        "selections": [
                          {
                            "alias": null,
                            "args": null,
                            "concreteType": "Store",
                            "kind": "LinkedField",
                            "name": "node",
                            "plural": false,
                            "selections": [
                              (v2/*: any*/),
                              {
                                "alias": null,
                                "args": null,
                                "kind": "ScalarField",
                                "name": "date",
                                "storageKey": null
                              }
                            ],
                            "storageKey": null
                          }
                        ],
                        "storageKey": null
                      }
                    ],
                    "storageKey": "stores(first:10)"
                  },
                  {
                    "alias": null,
                    "args": null,
                    "kind": "ScalarField",
                    "name": "id",
                    "storageKey": null
                  }
                ],
                "storageKey": null
              }
            ],
            "storageKey": null
          }
        ],
        "storageKey": null
      }
    ]
  },
  "params": {
    "cacheID": "8d301db6754907e8ef81aef60f0699f0",
    "id": null,
    "metadata": {},
    "name": "CalendarRefetchQuery",
    "operationKind": "query",
    "text": "query CalendarRefetchQuery(\n  $after: String\n  $filters: ReleaseFilter\n  $first: Int = 10\n) {\n  ...Calendar_query_1XoDko\n}\n\nfragment Calendar_query_1XoDko on Query {\n  releases(first: $first, after: $after, filters: $filters) {\n    edges {\n      node {\n        name\n        image\n        stores(first: 10) {\n          edges {\n            node {\n              name\n              date\n            }\n          }\n        }\n        id\n      }\n    }\n  }\n}\n"
  }
};
})();
(node as any).hash = 'f4dfe0a7d6754e3c50675d1361d8bc6f';
export default node;
