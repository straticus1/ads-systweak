//go:build darwin && cgo
#import <Foundation/Foundation.h>
#import <ServiceManagement/ServiceManagement.h>
#import <NetworkExtension/NetworkExtension.h>
#import <DiskArbitration/DiskArbitration.h>
#import <IOKit/ps/IOPowerSources.h>
#import <IOKit/ps/IOPSKeys.h>
#import <IOKit/pwr_mgt/IOPMLib.h>
#import <ApplicationServices/ApplicationServices.h>
#import <Security/SecTask.h>
#import <OSLog/OSLog.h>
#import <EndpointSecurity/EndpointSecurity.h>
#include <sys/mount.h>
#include <stdlib.h>

static NSMutableDictionary *result(NSString *id, NSString *summary) {
 return [@{@"id":id,@"status":@"ok",@"summary":summary} mutableCopy];
}
static void unavailable(NSMutableDictionary *r, NSString *message) {r[@"status"]=@"unavailable";r[@"warnings"]=@[message ?: @"Native API failed."];}
static id entitlement(NSString *name) {
 SecTaskRef task=SecTaskCreateFromSelf(NULL);if(!task)return nil;
 CFTypeRef value=SecTaskCopyValueForEntitlement(task,(__bridge CFStringRef)name,NULL);CFRelease(task);
 return CFBridgingRelease(value);
}
static NSDictionary *power(void) {
 NSMutableDictionary *r=result(@"power",@"Current power sources, thermal pressure and active power assertion counts.");
 NSMutableDictionary *data=[NSMutableDictionary dictionary];
 NSProcessInfo *p=NSProcessInfo.processInfo;
 NSArray *thermal=@[@"nominal",@"fair",@"serious",@"critical"];
 if (@available(macOS 12.0,*)) data[@"lowPowerMode"]=@(p.lowPowerModeEnabled);
 NSInteger state=p.thermalState;data[@"thermalState"]=state>=0 && state<4 ? thermal[state] : @"unknown";
 CFTypeRef info=IOPSCopyPowerSourcesInfo();
 NSMutableArray *sources=[NSMutableArray array];
 if(info) {
  NSArray *list=CFBridgingRelease(IOPSCopyPowerSourcesList(info));
  for(id item in list) {
   NSDictionary *desc=(__bridge NSDictionary *)IOPSGetPowerSourceDescription(info,(__bridge CFTypeRef)item);
   NSMutableDictionary *source=[NSMutableDictionary dictionary];
   for(NSString *key in @[@kIOPSTypeKey,@kIOPSPowerSourceStateKey,@kIOPSIsChargingKey,@kIOPSCurrentCapacityKey,@kIOPSMaxCapacityKey,@kIOPSBatteryHealthKey,@kIOPSBatteryHealthConditionKey]) {if(desc[key])source[key]=desc[key];}
   [sources addObject:source];
  }
  CFRelease(info);
 } else {r[@"status"]=@"partial";r[@"warnings"]=@[@"Power source information is unavailable."];}
 data[@"powerSources"]=sources;
 CFDictionaryRef assertions=NULL;IOReturn status=IOPMCopyAssertionsStatus(&assertions);
 if(status==kIOReturnSuccess && assertions)data[@"assertions"]=CFBridgingRelease(assertions);
 else {r[@"status"]=@"partial";r[@"warnings"]=@[@"Power assertion status is unavailable."];}
 data[@"batteryHealthNote"]=@"Health appears only when the power source supplies it. Charge capacity is not a battery wear measurement.";
 r[@"data"]=data;return r;
}
static NSDictionary *disks(void) {
 NSMutableDictionary *r=result(@"disks",@"Mounted local disks with Disk Arbitration descriptions and current mount flags.");
 DASessionRef session=DASessionCreate(NULL);if(!session){unavailable(r,@"Cannot connect to Disk Arbitration.");return r;}
 struct statfs *mounts=NULL;int count=getmntinfo(&mounts,MNT_NOWAIT);
 if(count==0){CFRelease(session);unavailable(r,@"Cannot read mounted filesystems.");return r;}
 NSMutableArray *items=[NSMutableArray array];NSMutableArray *warnings=[NSMutableArray array];
 for(int i=0;i<count && items.count<256;i++) {
  struct statfs m=mounts[i];if(strncmp(m.f_mntfromname,"/dev/",5)!=0)continue;
  NSMutableDictionary *item=[@{@"device":@(m.f_mntfromname),@"mount":@(m.f_mntonname),@"filesystem":@(m.f_fstypename),@"readOnly":@((BOOL)((m.f_flags&MNT_RDONLY)!=0)),@"noExec":@((BOOL)((m.f_flags&MNT_NOEXEC)!=0)),@"noSuid":@((BOOL)((m.f_flags&MNT_NOSUID)!=0)),@"noDeviceFiles":@((BOOL)((m.f_flags&MNT_NODEV)!=0))} mutableCopy];
  DADiskRef disk=DADiskCreateFromBSDName(NULL,session,m.f_mntfromname);
  NSDictionary *desc=disk ? CFBridgingRelease(DADiskCopyDescription(disk)) : nil;
  if(desc) {for(NSString *key in @[(__bridge NSString *)kDADiskDescriptionDeviceInternalKey,(__bridge NSString *)kDADiskDescriptionDeviceProtocolKey,(__bridge NSString *)kDADiskDescriptionMediaRemovableKey,(__bridge NSString *)kDADiskDescriptionMediaWritableKey])if(desc[key])item[key]=desc[key];}
  else [warnings addObject:[NSString stringWithFormat:@"No Disk Arbitration description for %s",m.f_mntfromname]];
  if(disk)CFRelease(disk);[items addObject:item];
 }
 CFRelease(session);r[@"data"]=items;
 if(warnings.count){r[@"status"]=@"partial";r[@"warnings"]=warnings;}
 return r;
}
static NSDictionary *services(void) {
 NSMutableDictionary *r=result(@"services",@"SMAppService status for this application and its bundled helpers only.");
 if (@available(macOS 13.0,*)) {
  NSBundle *bundle=NSBundle.mainBundle;
  if(![bundle.bundlePath.pathExtension isEqual:@"app"]){unavailable(r,@"This executable is not running from an app bundle. Launch the packaged application to inspect its services.");return r;}
  NSMutableArray *items=[NSMutableArray array];
  NSArray *states=@[@"not registered",@"enabled",@"requires approval",@"not found"];
  void (^add)(NSString *,SMAppService *)=^(NSString *name,SMAppService *svc){NSInteger s=svc.status;[items addObject:@{@"service":name,@"status":s>=0 && s<4 ? states[s] : @"unknown"}];};
  add(@"Main application",SMAppService.mainAppService);
  for(NSString *folder in @[@"LaunchAgents",@"LaunchDaemons"]) {
   NSString *path=[bundle.bundlePath stringByAppendingPathComponent:[@"Contents/Library" stringByAppendingPathComponent:folder]];
   for(NSString *file in [NSFileManager.defaultManager contentsOfDirectoryAtPath:path error:nil])if([file.pathExtension isEqual:@"plist"])add(file,[folder isEqual:@"LaunchAgents"] ? [SMAppService agentServiceWithPlistName:file] : [SMAppService daemonServiceWithPlistName:file]);
  }
  NSString *loginPath=[bundle.bundlePath stringByAppendingPathComponent:@"Contents/Library/LoginItems"];
  for(NSString *file in [NSFileManager.defaultManager contentsOfDirectoryAtPath:loginPath error:nil]) {NSBundle *helper=[NSBundle bundleWithPath:[loginPath stringByAppendingPathComponent:file]];if(helper.bundleIdentifier)add(helper.bundleIdentifier,[SMAppService loginItemServiceWithIdentifier:helper.bundleIdentifier]);}
  r[@"data"]=items;r[@"warnings"]=@[@"Other applications' background items remain in the legacy Autoruns inventory and macOS Login Items settings."];
 } else unavailable(r,@"SMAppService requires macOS 13 or newer.");
 return r;
}
static NSDictionary *vpnSummary(NEVPNManager *manager) {
 NSArray *states=@[@"invalid",@"disconnected",@"connecting",@"connected",@"reasserting",@"disconnecting"];
 NSInteger state=manager.connection.status;
 return @{@"configured":@(manager.protocolConfiguration!=nil),@"enabled":@(manager.enabled),@"connection":state>=0 && state<6 ? states[state] : @"unknown"};
}
static BOOL waitFor(BOOL (^finished)(void)) {
 NSDate *deadline=[NSDate dateWithTimeIntervalSinceNow:8];
 while(!finished() && deadline.timeIntervalSinceNow>0)[NSRunLoop.currentRunLoop runUntilDate:[NSDate dateWithTimeIntervalSinceNow:0.02]];
 return finished();
}
static NSDictionary *network(void) {
 NSMutableDictionary *r=result(@"network",@"VPN configurations visible to this application; other apps' tunnels are outside this API's scope.");
 id personal=entitlement(@"com.apple.developer.networking.vpn.api");
 id extension=entitlement(@"com.apple.developer.networking.networkextension");
 BOOL canPersonal=[personal isKindOfClass:NSArray.class] && [personal containsObject:@"allow-vpn"];
 BOOL canTunnel=[extension isKindOfClass:NSArray.class] && ([extension containsObject:@"packet-tunnel-provider"] || [extension containsObject:@"packet-tunnel-provider-systemextension"]);
 if(!canPersonal && !canTunnel) {unavailable(r,@"This build lacks Personal VPN and packet tunnel entitlements. No configuration was requested or changed.");return r;}
 NSMutableDictionary *data=[NSMutableDictionary dictionary];NSMutableArray *warnings=[NSMutableArray array];
 if(canPersonal) {
  __block BOOL done=NO;__block NSError *failure=nil;
  NEVPNManager *manager=NEVPNManager.sharedManager;
  [manager loadFromPreferencesWithCompletionHandler:^(NSError *error){failure=error;done=YES;}];
  if(!waitFor(^BOOL{return done;}) || failure)[warnings addObject:failure.localizedDescription ?: @"Personal VPN query timed out."];
  else data[@"personalVPN"]=vpnSummary(manager);
 }else [warnings addObject:@"Personal VPN entitlement is unavailable."];
 if(canTunnel) {
  __block BOOL done=NO;__block NSError *failure=nil;__block NSArray *managers=nil;
  [NETunnelProviderManager loadAllFromPreferencesWithCompletionHandler:^(NSArray *items,NSError *error){managers=items;failure=error;done=YES;}];
  if(!waitFor(^BOOL{return done;}) || failure)[warnings addObject:failure.localizedDescription ?: @"Packet tunnel query timed out."];
  else {NSMutableArray *items=[NSMutableArray array];for(NEVPNManager *manager in managers) {if(items.count>=128){[warnings addObject:@"Tunnel results capped at 128."];break;}[items addObject:vpnSummary(manager)];}data[@"packetTunnels"]=items;}
 }else [warnings addObject:@"Packet tunnel entitlement is unavailable."];
 r[@"data"]=data;if(warnings.count){r[@"status"]=data.count ? @"partial" : @"unavailable";r[@"warnings"]=warnings;}
 return r;
}
static NSDictionary *logs(void) {
 NSMutableDictionary *r=result(@"logs",@"Up to 50 recent error/fault entries for defaults, launchctl, pmset and ads-systweak, from the last five minutes.");
 if (@available(macOS 10.15,*)) {
  NSError *error=nil;OSLogStore *store=[OSLogStore localStoreAndReturnError:&error];
  if(!store){unavailable(r,error.localizedDescription);return r;}
  NSPredicate *predicate=[NSPredicate predicateWithFormat:@"(process IN %@) AND (messageType == 'error' OR messageType == 'fault')",@[@"defaults",@"launchctl",@"pmset",@"ads-systweak"]];
  NSDate *cutoff=[NSDate dateWithTimeIntervalSinceNow:-300];
  OSLogEnumerator *entries=[store entriesEnumeratorWithOptions:OSLogEnumeratorReverse position:nil predicate:predicate error:&error];
  if(!entries){unavailable(r,error.localizedDescription);return r;}
  NSMutableArray *items=[NSMutableArray array];
  for(OSLogEntry *entry in entries) {
   if([entry.date compare:cutoff]==NSOrderedAscending)break;
   if(![entry isKindOfClass:OSLogEntryLog.class])continue;
   OSLogEntryLog *log=(OSLogEntryLog *)entry;
   // Deliberately omit message text: it can contain preference values and paths.
   [items addObject:@{@"date":entry.date.description,@"process":log.process,@"subsystem":log.subsystem,@"category":log.category,@"level":@(log.level)}];
   if(items.count>=50)break;
  }
  r[@"data"]=items;r[@"warnings"]=@[@"Message text is omitted to avoid exposing preference values. The local log store may require an administrator account. An empty result is not proof that tools succeeded."];
 }else unavailable(r,@"OSLogStore requires macOS 10.15 or newer.");
 return r;
}
static NSDictionary *permissions(void) {
 NSMutableDictionary *r=result(@"permissions",@"Non-prompting privacy checks for this executable; no TCC database access.");
 r[@"data"]=@{@"accessibilityTrusted":@(AXIsProcessTrusted()),@"screenCapturePreflight":@(CGPreflightScreenCaptureAccess()),@"fullDiskAccess":@"Not inferred. Review System Settings > Privacy & Security > Full Disk Access if a relevant scan is denied.",@"automation":@"Not queried: Automation permission is target-specific and requesting it may prompt.",@"identity":@"Results apply to the diagnostic subprocess in this build; permission attribution can depend on the launching terminal or app bundle."};return r;
}
static NSDictionary *endpoint(void) {
 NSMutableDictionary *r=result(@"endpoint",@"Endpoint Security client readiness only; no subscriptions or event collection.");
 if(![entitlement(@"com.apple.developer.endpoint-security.client") isEqual:@YES]){unavailable(r,@"This build lacks Apple's Endpoint Security entitlement. The core diagnostics remain available.");return r;}
 es_client_t *client=NULL;es_new_client_result_t code=es_new_client(&client,^(es_client_t *c,const es_message_t *m){});
 if(code==ES_NEW_CLIENT_RESULT_SUCCESS){es_delete_client(client);r[@"data"]=@{@"clientReady":@YES};}
 else {unavailable(r,[NSString stringWithFormat:@"Endpoint Security client unavailable (code %d). Check signing, required privileges and Full Disk Access.",code]);}
 return r;
}
char *ads_native_collect(const char *category) {
 @autoreleasepool {
  NSString *id=[NSString stringWithUTF8String:category];NSDictionary *r;
  @try {
   if([id isEqual:@"power"])r=power();else if([id isEqual:@"disks"])r=disks();else if([id isEqual:@"services"])r=services();else if([id isEqual:@"network"])r=network();else if([id isEqual:@"logs"])r=logs();else if([id isEqual:@"permissions"])r=permissions();else if([id isEqual:@"endpoint"])r=endpoint();else r=@{@"id":id,@"status":@"unavailable",@"summary":@"Unknown diagnostic."};
  } @catch(NSException *exception) {r=@{@"id":id,@"status":@"unavailable",@"summary":exception.reason ?: @"Native API exception"};}
  NSData *json=[NSJSONSerialization dataWithJSONObject:r options:0 error:nil];
  if(!json)return NULL;
  return strdup([[NSString alloc] initWithData:json encoding:NSUTF8StringEncoding].UTF8String);
 }
}
