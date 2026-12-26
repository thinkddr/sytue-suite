// Temporary probe: adds a virtual display with a given size in points and millimetres.
// usage: virtual W H mmW mmH right|main   (keeps running; the display lives as long as it does)
#import <AppKit/AppKit.h>
@interface CGVirtualDisplayDescriptor : NSObject
@property(retain) dispatch_queue_t queue; @property(retain) NSString *name;
@property unsigned int maxPixelsWide, maxPixelsHigh, serialNum, productID, vendorID;
@property CGSize sizeInMillimeters;
@end
@interface CGVirtualDisplayMode : NSObject
- (instancetype)initWithWidth:(unsigned)w height:(unsigned)h refreshRate:(double)r;
@end
@interface CGVirtualDisplaySettings : NSObject
@property(retain) NSArray *modes; @property unsigned int hiDPI;
@end
@interface CGVirtualDisplay : NSObject
- (instancetype)initWithDescriptor:(id)d; - (BOOL)applySettings:(id)s;
@property(readonly) unsigned int displayID;
@end
int main(int n, char **a) { @autoreleasepool {
  unsigned w = atoi(a[1]), h = atoi(a[2]);
  CGVirtualDisplayDescriptor *d = [NSClassFromString(@"CGVirtualDisplayDescriptor") new];
  d.queue = dispatch_get_main_queue(); d.name = @"Laptop"; d.maxPixelsWide = w * 2; d.maxPixelsHigh = h * 2;
  d.sizeInMillimeters = CGSizeMake(atof(a[3]), atof(a[4])); d.serialNum = 1; d.productID = 0x1234; d.vendorID = 0x3456;
  CGVirtualDisplay *v = [[NSClassFromString(@"CGVirtualDisplay") alloc] initWithDescriptor:d];
  CGVirtualDisplaySettings *s = [NSClassFromString(@"CGVirtualDisplaySettings") new]; s.hiDPI = 1;
  s.modes = @[[[NSClassFromString(@"CGVirtualDisplayMode") alloc] initWithWidth:w height:h refreshRate:60]];
  BOOL ok = [v applySettings:s];
  [NSThread sleepForTimeInterval:2];
  CGDirectDisplayID ids[8], otro = 0; uint32_t c = 0; CGGetActiveDisplayList(8, ids, &c);
  for (uint32_t i = 0; i < c; i++) if (ids[i] != v.displayID) otro = ids[i];
  CGDisplayConfigRef g; CGBeginDisplayConfiguration(&g);
  if (!strcmp(a[5], "main")) { CGConfigureDisplayOrigin(g, v.displayID, 0, 0); CGConfigureDisplayOrigin(g, otro, w, 0); }
  else { CGConfigureDisplayOrigin(g, otro, 0, 0); CGConfigureDisplayOrigin(g, v.displayID, (int)CGDisplayBounds(otro).size.width, 0); }
  CGError e = CGCompleteDisplayConfiguration(g, kCGConfigureForSession);
  [NSThread sleepForTimeInterval:2];
  printf("virtual id=%u apply=%d arrange=%d\n", v.displayID, ok, e);
  CGGetActiveDisplayList(8, ids, &c);
  for (uint32_t i = 0; i < c; i++) { CGRect b = CGDisplayBounds(ids[i]); CGSize m = CGDisplayScreenSize(ids[i]);
    printf("display %u main=%d %.0fx%.0f+%.0f+%.0f mm=%.0fx%.0f dpi=%.1f\n", ids[i], CGDisplayIsMain(ids[i]), b.size.width, b.size.height, b.origin.x, b.origin.y, m.width, m.height, b.size.width / (int)m.width * 25.4); }
  fflush(stdout); CFRunLoopRun();
} }
