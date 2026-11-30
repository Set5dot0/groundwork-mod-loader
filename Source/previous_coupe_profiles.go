package main

// Exact prior standalone and launcher builds can use their verified backup
// when switching to the new dealer listing.
var previousCoupeBuilds = map[string]bool{
	"b56e3df0f58c9c610ccbf7b7583dda12645236897df41729f560dcf407c9b5be": true, // Standalone
	"13dfc26ae67104cec7a3d869f225f2d988f4e05787f60662f2c8e7111a8f184b": true, // Standalone with selector
	"b13ac905143e6e63615e0ba833fe23c21c8454009cbdfbf0a1a28167bad24385": true, // Slots
	"0de1bace493dd68c87c752f7012534dd6eeb391f3d4dcd0d29e2c615d7ee6354": true, // Slots with selector
	"ae834b31e2933a998fd28273d8afa7280103d6c541c3dae34702bdd7f4d9061b": true, // Railway
	"3269cbd4fbbd304f631659142f49ee0eaf72173d699c031fdc9bb213594361be": true, // Railway and Slots
	"969bfb3b47a85d4ff208c3dc2a7a62f7b7b0c760ffeec1f9b1a5c1fd8cabc827": true, // Railway with automatic sound
	"e0ff37a8fe42c71b1476124ad33d33a6a6eeeea92e266dd5ff29756b15f277b3": true, // Railway and Slots with sound
}
