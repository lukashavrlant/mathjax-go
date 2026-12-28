// Copyright (c) 2018-2022 The MathJax Consortium
// Color portions Copyright (c) 2018-2022 Omar Al-Ithawi and The MathJax Consortium
// SPDX-License-Identifier: Apache-2.0
// Go declarative translation of the MathJax 3.2.2 base, AMS, mathtools,
// AMS-CD, braket, cases, empheq, newcommand, color, enclose,
// cancel, gensymb, and mhchem Configuration.ts files.

package tex

import "slices"

// mjSourceMaps lists the package mapping files in source order.
var mjSourceMaps = slices.Concat(
	mjSourceBaseMaps, mjSourceAMSMaps, mjSourceMathtoolsMaps, mjSourceAmsCdBraketCasesMaps,
	mjSourceEmpheqNewcommandMaps, mjSourceSelectedExtensionMaps,
)
