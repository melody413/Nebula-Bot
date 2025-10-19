/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ReaderFragment } from "relay-runtime";

import { FragmentRefs } from "relay-runtime";
export type ShipmentRow_shipmentTracker = {
    readonly id: string;
    readonly name: string;
    readonly trackingID: string;
    readonly " $refType": "ShipmentRow_shipmentTracker";
};
export type ShipmentRow_shipmentTracker$data = ShipmentRow_shipmentTracker;
export type ShipmentRow_shipmentTracker$key = {
    readonly " $data"?: ShipmentRow_shipmentTracker$data | undefined;
    readonly " $fragmentRefs": FragmentRefs<"ShipmentRow_shipmentTracker">;
};



const node: ReaderFragment = {
  "argumentDefinitions": [],
  "kind": "Fragment",
  "metadata": null,
  "name": "ShipmentRow_shipmentTracker",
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
  "type": "ShipmentTracker",
  "abstractKey": null
};
(node as any).hash = '94f68dff7763628cae2e2e8e702f2cfd';
export default node;
