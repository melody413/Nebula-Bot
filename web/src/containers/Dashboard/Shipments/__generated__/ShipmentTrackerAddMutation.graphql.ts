/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ConcreteRequest } from "relay-runtime";

export type ShipmentTrackerAddInput = {
    trackingID: string;
    name: string;
};
export type ShipmentTrackerAddMutationVariables = {
    input: ShipmentTrackerAddInput;
    connections: Array<string>;
};
export type ShipmentTrackerAddMutationResponse = {
    readonly ShipmentTrackerAdd: {
        readonly error: string | null;
        readonly shipmentTrackerEdge: {
            readonly __typename: string;
            readonly cursor: string | null;
            readonly node: {
                readonly id: string;
                readonly name: string;
                readonly trackingID: string;
            } | null;
        } | null;
    } | null;
};
export type ShipmentTrackerAddMutation = {
    readonly response: ShipmentTrackerAddMutationResponse;
    readonly variables: ShipmentTrackerAddMutationVariables;
};



/*
mutation ShipmentTrackerAddMutation(
  $input: ShipmentTrackerAddInput!
) {
  ShipmentTrackerAdd(input: $input) {
    error
    shipmentTrackerEdge {
      __typename
      cursor
      node {
        id
        name
        trackingID
      }
    }
  }
}
*/

const node: ConcreteRequest = (function(){
var v0 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "connections"
},
v1 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "input"
},
v2 = [
  {
    "kind": "Variable",
    "name": "input",
    "variableName": "input"
  }
],
v3 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "error",
  "storageKey": null
},
v4 = {
  "alias": null,
  "args": null,
  "concreteType": "ShipmentTrackerEdge",
  "kind": "LinkedField",
  "name": "shipmentTrackerEdge",
  "plural": false,
  "selections": [
    {
      "alias": null,
      "args": null,
      "kind": "ScalarField",
      "name": "__typename",
      "storageKey": null
    },
    {
      "alias": null,
      "args": null,
      "kind": "ScalarField",
      "name": "cursor",
      "storageKey": null
    },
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
        }
      ],
      "storageKey": null
    }
  ],
  "storageKey": null
};
return {
  "fragment": {
    "argumentDefinitions": [
      (v0/*: any*/),
      (v1/*: any*/)
    ],
    "kind": "Fragment",
    "metadata": null,
    "name": "ShipmentTrackerAddMutation",
    "selections": [
      {
        "alias": null,
        "args": (v2/*: any*/),
        "concreteType": "ShipmentTrackerAddPayload",
        "kind": "LinkedField",
        "name": "ShipmentTrackerAdd",
        "plural": false,
        "selections": [
          (v3/*: any*/),
          (v4/*: any*/)
        ],
        "storageKey": null
      }
    ],
    "type": "Mutation",
    "abstractKey": null
  },
  "kind": "Request",
  "operation": {
    "argumentDefinitions": [
      (v1/*: any*/),
      (v0/*: any*/)
    ],
    "kind": "Operation",
    "name": "ShipmentTrackerAddMutation",
    "selections": [
      {
        "alias": null,
        "args": (v2/*: any*/),
        "concreteType": "ShipmentTrackerAddPayload",
        "kind": "LinkedField",
        "name": "ShipmentTrackerAdd",
        "plural": false,
        "selections": [
          (v3/*: any*/),
          (v4/*: any*/),
          {
            "alias": null,
            "args": null,
            "filters": null,
            "handle": "appendEdge",
            "key": "",
            "kind": "LinkedHandle",
            "name": "shipmentTrackerEdge",
            "handleArgs": [
              {
                "kind": "Variable",
                "name": "connections",
                "variableName": "connections"
              }
            ]
          }
        ],
        "storageKey": null
      }
    ]
  },
  "params": {
    "cacheID": "df57366efc02b486bbf79043aa1ddfdb",
    "id": null,
    "metadata": {},
    "name": "ShipmentTrackerAddMutation",
    "operationKind": "mutation",
    "text": "mutation ShipmentTrackerAddMutation(\n  $input: ShipmentTrackerAddInput!\n) {\n  ShipmentTrackerAdd(input: $input) {\n    error\n    shipmentTrackerEdge {\n      __typename\n      cursor\n      node {\n        id\n        name\n        trackingID\n      }\n    }\n  }\n}\n"
  }
};
})();
(node as any).hash = '90a408a55b1bd6e7497e2658922cbc80';
export default node;
