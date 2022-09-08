// DO NOT EDIT -- generated from crossref.proto

import {  } from '../gen_test.proto';
import * as testdata_sub from './sub';

export interface CrossRefs {
  outer: Outer | null;
  nested: Outer.Nested | null;
  sub: testdata_sub.Sub | null;
  subnested: testdata_sub.Sub.Nested | null;
}
