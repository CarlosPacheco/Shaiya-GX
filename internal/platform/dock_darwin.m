#import <Cocoa/Cocoa.h>

void gxSetDockIcon(const void *data, unsigned long length) {
	@autoreleasepool {
		NSData *bytes = [NSData dataWithBytes:data length:length];
		NSImage *image = [[NSImage alloc] initWithData:bytes];
		if (image != nil) {
			[NSApp setApplicationIconImage:image];
		}
	}
}
