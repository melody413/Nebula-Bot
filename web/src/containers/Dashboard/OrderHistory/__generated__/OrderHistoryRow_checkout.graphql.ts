/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ReaderFragment } from "relay-runtime";

import { FragmentRefs } from "relay-runtime";
export type OrderHistoryRow_checkout = {
    readonly id: string;
    readonly date: string;
    readonly amount: number;
    readonly product: {
        readonly image: string;
    };
    readonly " $refType": "OrderHistoryRow_checkout";
};
export type OrderHistoryRow_checkout$data = OrderHistoryRow_checkout;
export type OrderHistoryRow_checkout$key = {
    readonly " $data"?: OrderHistoryRow_checkout$data | undefined;
    readonly " $fragmentRefs": FragmentRefs<"OrderHistoryRow_checkout">;
};



const node: ReaderFragment = {
  "argumentDefinitions": [],
  "kind": "Fragment",
  "metadata": null,
  "name": "OrderHistoryRow_checkout",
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
      "name": "date",
      "storageKey": null
    },
    {
      "alias": null,
      "args": null,
      "kind": "ScalarField",
      "name": "amount",
      "storageKey": null
    },
    {
      "alias": null,
      "args": null,
      "concreteType": "Product",
      "kind": "LinkedField",
      "name": "product",
      "plural": false,
      "selections": [
        {
          "alias": null,
          "args": null,
          "kind": "ScalarField",
          "name": "image",
          "storageKey": null
        }
      ],
      "storageKey": null
    }
  ],
  "type": "Checkout",
  "abstractKey": null
};
(node as any).hash = '98bd5264be4a366ecf6992d7ba523849';
export default node;
