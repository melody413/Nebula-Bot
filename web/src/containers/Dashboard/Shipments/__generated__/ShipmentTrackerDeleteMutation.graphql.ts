/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ConcreteRequest } from "relay-runtime";

export type ShipmentTrackerDeleteInput = {
    id: string;
};
export type ShipmentTrackerDeleteMutationVariables = {
    input: ShipmentTrackerDeleteInput;
    connections: Array<string>;
};
export type ShipmentTrackerDeleteMutationResponse = {
    readonly ShipmentTrackerDelete: {
        readonly error: string | null;
        readonly deletedShipmentTrackerId: string | null;
    } | null;
};
export type ShipmentTrackerDeleteMutation = {
    readonly response: ShipmentTrackerDeleteMutationResponse;
    readonly variables: ShipmentTrackerDeleteMutationVariables;
};



/*
mutation ShipmentTrackerDeleteMutation(
  $input: ShipmentTrackerDeleteInput!
) {
  ShipmentTrackerDelete(input: $input) {
    error
    deletedShipmentTrackerId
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
  "kind": "ScalarField",
  "name": "deletedShipmentTrackerId",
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
    "name": "ShipmentTrackerDeleteMutation",
    "selections": [
      {
        "alias": null,
        "args": (v2/*: any*/),
        "concreteType": "ShipmentTrackerDeletePayload",
        "kind": "LinkedField",
        "name": "ShipmentTrackerDelete",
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
    "name": "ShipmentTrackerDeleteMutation",
    "selections": [
      {
        "alias": null,
        "args": (v2/*: any*/),
        "concreteType": "ShipmentTrackerDeletePayload",
        "kind": "LinkedField",
        "name": "ShipmentTrackerDelete",
        "plural": false,
        "selections": [
          (v3/*: any*/),
          (v4/*: any*/),
          {
            "alias": null,
            "args": null,
            "filters": null,
            "handle": "deleteEdge",
            "key": "",
            "kind": "ScalarHandle",
            "name": "deletedShipmentTrackerId",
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
    "cacheID": "04d382ec17111538572f81281877a041",
    "id": null,
    "metadata": {},
    "name": "ShipmentTrackerDeleteMutation",
    "operationKind": "mutation",
    "text": "mutation ShipmentTrackerDeleteMutation(\n  $input: ShipmentTrackerDeleteInput!\n) {\n  ShipmentTrackerDelete(input: $input) {\n    error\n    deletedShipmentTrackerId\n  }\n}\n"
  }
};
})();
(node as any).hash = '1397daa2a7d28c1a912d11e5c223d5d4';
export default node;
