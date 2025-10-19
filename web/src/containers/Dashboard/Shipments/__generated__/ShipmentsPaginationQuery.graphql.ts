/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ConcreteRequest } from "relay-runtime";

import { FragmentRefs } from "relay-runtime";
export type ShipmentsPaginationQueryVariables = {
    after?: string | null | undefined;
    first?: number | null | undefined;
};
export type ShipmentsPaginationQueryResponse = {
    readonly " $fragmentRefs": FragmentRefs<"Shipments_query">;
};
export type ShipmentsPaginationQuery = {
    readonly response: ShipmentsPaginationQueryResponse;
    readonly variables: ShipmentsPaginationQueryVariables;
};



/*
query ShipmentsPaginationQuery(
  $after: String
  $first: Int = 3
) {
  ...Shipments_query_2HEEH6
}

fragment ShipmentRow_shipmentTracker on ShipmentTracker {
  id
  name
  trackingID
}

fragment Shipments_query_2HEEH6 on Query {
  shipmentTrackers(first: $first, after: $after) {
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
    edges {
      node {
        id
        name
        trackingID
        ...ShipmentRow_shipmentTracker
        __typename
      }
      cursor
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
    "defaultValue": 3,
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
    "name": "first",
    "variableName": "first"
  }
];
return {
  "fragment": {
    "argumentDefinitions": (v0/*: any*/),
    "kind": "Fragment",
    "metadata": null,
    "name": "ShipmentsPaginationQuery",
    "selections": [
      {
        "args": (v1/*: any*/),
        "kind": "FragmentSpread",
        "name": "Shipments_query"
      }
    ],
    "type": "Query",
    "abstractKey": null
  },
  "kind": "Request",
  "operation": {
    "argumentDefinitions": (v0/*: any*/),
    "kind": "Operation",
    "name": "ShipmentsPaginationQuery",
    "selections": [
      {
        "alias": null,
        "args": (v1/*: any*/),
        "concreteType": "ShipmentTrackerConnection",
        "kind": "LinkedField",
        "name": "shipmentTrackers",
        "plural": false,
        "selections": [
          {
            "alias": null,
            "args": null,
            "concreteType": "PageInfo",
            "kind": "LinkedField",
            "name": "pageInfo",
            "plural": false,
            "selections": [
              {
                "alias": null,
                "args": null,
                "kind": "ScalarField",
                "name": "hasNextPage",
                "storageKey": null
              },
              {
                "alias": null,
                "args": null,
                "kind": "ScalarField",
                "name": "hasPreviousPage",
                "storageKey": null
              },
              {
                "alias": null,
                "args": null,
                "kind": "ScalarField",
                "name": "startCursor",
                "storageKey": null
              },
              {
                "alias": null,
                "args": null,
                "kind": "ScalarField",
                "name": "endCursor",
                "storageKey": null
              }
            ],
            "storageKey": null
          },
          {
            "alias": null,
            "args": null,
            "concreteType": "ShipmentTrackerEdge",
            "kind": "LinkedField",
            "name": "edges",
            "plural": true,
            "selections": [
              {
                "alias": null,
                "args": null,
                "concreteType": "ShipmentTracker",
                "kind": "LinkedField",
                "name": "node",
                "plural": false,
                "selections": [
                  {
                    "alias": null,
                    "args": null,
                    "kind": "ScalarField",
                    "name": "id",
                    "storageKey": null
                  },
                  {
                    "alias": null,
                    "args": null,
                    "kind": "ScalarField",
                    "name": "name",
                    "storageKey": null
                  },
                  {
                    "alias": null,
                    "args": null,
                    "kind": "ScalarField",
                    "name": "trackingID",
                    "storageKey": null
                  },
                  {
                    "alias": null,
                    "args": null,
                    "kind": "ScalarField",
                    "name": "__typename",
                    "storageKey": null
                  }
                ],
                "storageKey": null
              },
              {
                "alias": null,
                "args": null,
                "kind": "ScalarField",
                "name": "cursor",
                "storageKey": null
              }
            ],
            "storageKey": null
          }
        ],
        "storageKey": null
      },
      {
        "alias": null,
        "args": (v1/*: any*/),
        "filters": [],
        "handle": "connection",
        "key": "Shipments_shipmentTrackers",
        "kind": "LinkedHandle",
        "name": "shipmentTrackers"
      }
    ]
  },
  "params": {
    "cacheID": "17957d4108daf741a70d9c1bcaeef9c3",
    "id": null,
    "metadata": {},
    "name": "ShipmentsPaginationQuery",
    "operationKind": "query",
    "text": "query ShipmentsPaginationQuery(\n  $after: String\n  $first: Int = 3\n) {\n  ...Shipments_query_2HEEH6\n}\n\nfragment ShipmentRow_shipmentTracker on ShipmentTracker {\n  id\n  name\n  trackingID\n}\n\nfragment Shipments_query_2HEEH6 on Query {\n  shipmentTrackers(first: $first, after: $after) {\n    pageInfo {\n      hasNextPage\n      hasPreviousPage\n      startCursor\n      endCursor\n    }\n    edges {\n      node {\n        id\n        name\n        trackingID\n        ...ShipmentRow_shipmentTracker\n        __typename\n      }\n      cursor\n    }\n  }\n}\n"
  }
};
})();
(node as any).hash = '1768b3f37c9fe25a628b5753f1bb8acd';
export default node;
